package serviceaccount

import (
	"encoding/json" // Less dependency and more stable with Go standard library
	"fmt"
	"strconv"
	"time"
)

// CalcRemainingDays parses the input JSON bytes of ServiceAccountList,
// calculates the remaining days until expiration for each ServiceAccount,
// sets the RemainingDays field, and returns the marshaled JSON result.
// All time calculations are performed in UTC.
// The remaining days are truncated (rounded down) to an integer value.
func CalcRemainingDays(original []byte) ([]byte, error) {
	var list ServiceAccountList

	if len(original) == 0 {
		return json.Marshal(ServiceAccountList{})
	}

	if err := json.Unmarshal(original, &list); err != nil {
		return nil, fmt.Errorf("unmarshal original service accounts: %w", err)
	}

	for i := range list.Data {
		sa := &list.Data[i]

		// Fast fail
		expireDate, err := time.ParseInLocation("20060102", sa.ExpirationDate, time.UTC)
		if err != nil {
			return nil, fmt.Errorf("parse expiration date %q: %w", sa.ExpirationDate, err)
		}

		// Calculate from UTC midnight today using integer seconds difference.
		nowUTC := time.Now().UTC().Truncate(24 * time.Hour)
		remainingSeconds := expireDate.Unix() - nowUTC.Unix()
		remainingDays := int(remainingSeconds / secondsPerDay)

		// Already expired even less than 24 hours
		if remainingDays == 0 && remainingSeconds <= 0 {
			remainingDays = remainingDays - 1
		}
		sa.RemainingDays = strconv.Itoa(remainingDays)
	}

	calculated, err := json.Marshal(&list)
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}

	return calculated, nil
}
