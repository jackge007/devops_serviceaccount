package serviceaccount

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// CalcRemainingDays parses ServiceAccountList JSON and fills RemainingDays.
// All time calculations are performed in UTC.
// Remaining days are truncated (rounded down) to full days.
func CalcRemainingDays(original []byte) ([]byte, error) {
	if len(original) == 0 {
		return json.Marshal(ServiceAccountList{})
	}

	var list ServiceAccountList
	if err := json.Unmarshal(original, &list); err != nil {
		return nil, fmt.Errorf("calculate: unmarshal original service accounts: %w", err)
	}

	todayUTC := time.Now().UTC().Truncate(24 * time.Hour)
	for i := range list.Data {
		sa := &list.Data[i]

		expireDate, err := time.ParseInLocation(yyyymmddLayout, sa.ExpirationDate, time.UTC)
		if err != nil {
			return nil, fmt.Errorf("calculate: parse expiration date %q: %w", sa.ExpirationDate, err)
		}

		remainingSeconds := expireDate.Unix() - todayUTC.Unix()
		remainingDays := int(remainingSeconds / secondsPerDay)

		if remainingDays == 0 && remainingSeconds <= 0 {
			remainingDays--
		}
		sa.RemainingDays = strconv.Itoa(remainingDays)
	}

	calculated, err := json.Marshal(&list)
	if err != nil {
		return nil, fmt.Errorf("calculate: marshal result: %w", err)
	}

	return calculated, nil
}
