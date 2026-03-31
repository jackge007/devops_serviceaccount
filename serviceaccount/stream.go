package serviceaccount

import (
	"fmt"
	"io"
	"log"
	"strconv"
	"time"

	json "github.com/goccy/go-json"
)

// FilterListStream reads a JSON stream containing service accounts, calculates
// RemainingDays for each record, and writes the updated JSON stream to w.
func FilterListStream(r io.Reader, w io.Writer) error {
	decoder := json.NewDecoder(r)
	encoder := json.NewEncoder(w)

	if err := findToken(decoder, "data"); err != nil {
		return fmt.Errorf("stream: find data field: %w", err)
	}

	t, err := decoder.Token()
	if err != nil || t != json.Delim('[') {
		return fmt.Errorf("stream: expected array start '[': %v", err)
	}

	if _, err := w.Write([]byte(`{"data":[`)); err != nil {
		return fmt.Errorf("stream: write output prefix: %w", err)
	}

	// Use UTC midnight to compute full-day remaining intervals.
	now := time.Now().UTC()
	nowUnix := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()

	isFirst := true
	for decoder.More() {
		var sa ServiceAccount
		if err := decoder.Decode(&sa); err != nil {
			return fmt.Errorf("stream: decode service account: %w", err)
		}

		targetUnix, err := parseYYYYMMDDToUnix(sa.ExpirationDate)
		if err == nil {
			remainingSeconds := targetUnix - nowUnix
			remainingDays := int(remainingSeconds / secondsPerDay)
			if remainingDays == 0 && remainingSeconds <= 0 {
				remainingDays = -1
			}
			sa.RemainingDays = strconv.Itoa(remainingDays)
		} else {
			sa.RemainingDays = "-1"
			log.Printf("stream: remainingDays: failed to filter user %s: %v", sa.UserName, err)
		}

		if !isFirst {
			if _, err := w.Write([]byte(`,`)); err != nil {
				return fmt.Errorf("stream: write item delimiter: %w", err)
			}
		}
		isFirst = false

		if err := encoder.Encode(sa); err != nil {
			return fmt.Errorf("stream: encode service account: %w", err)
		}
	}

	_, err = w.Write([]byte(`]}`))
	if err != nil {
		return fmt.Errorf("stream: write output suffix: %w", err)
	}
	return nil
}

// findToken scans JSON tokens until it finds the requested field name.
func findToken(dec *json.Decoder, key string) error {
	for {
		t, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if s, ok := t.(string); ok && s == key {
			return nil
		}
	}
	return fmt.Errorf("stream: key %q not found", key)
}

// parseYYYYMMDDToUnix parses an 8-digit UTC YYYYMMDD string to midnight unix seconds.
// It is specialized for this format and avoids extra allocations.
func parseYYYYMMDDToUnix(s string) (int64, error) {
	if len(s) != 8 {
		return 0, fmt.Errorf("stream: invalid date format: %s", s)
	}

	// Compiler Optimization: BCE Bounds Check Elimination
	_ = s[7]

	for i := range 8 {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("stream: invalid date format: %s", s)
		}
	}

	y := int(s[0]-'0')*1000 + int(s[1]-'0')*100 + int(s[2]-'0')*10 + int(s[3]-'0')
	m := time.Month(int(s[4]-'0')*10 + int(s[5]-'0'))
	d := int(s[6]-'0')*10 + int(s[7]-'0')

	if m < 1 || m > 12 {
		return 0, fmt.Errorf("stream: invalid date: %s", s)
	}

	var daysInMonth = [13]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

	limit := daysInMonth[m]
	if m == 2 && (y%4 == 0 && (y%100 != 0 || y%400 == 0)) {
		limit = 29 // Leap year February
	}

	if d < 1 || d > limit {
		return 0, fmt.Errorf("stream: invalid date: %s", s)
	}

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix(), nil
}
