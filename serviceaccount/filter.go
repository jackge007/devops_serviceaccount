package serviceaccount

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	jsoniter "github.com/json-iterator/go"
)

const (
	yyyymmddLayout = "20060102"   // UTC date format without separators
	secondsPerDay  = 60 * 60 * 24 // UTC day delta calculation
)

var (
	jsonAPI         = jsoniter.ConfigCompatibleWithStandardLibrary
	averageListSize = 100
)

var listPool = sync.Pool{
	New: func() any {
		// Reuse ServiceAccountList buffers to reduce GC pressure on hot paths.
		return &ServiceAccountList{
			Data: make([]ServiceAccount, 0, averageListSize),
		}
	},
}

// RemainingDaysUntil returns full days from nowUnix to ExpirationDate.
// nowUnix should be a UTC timestamp truncated to midnight for correct day-boundary semantics.
func (sa *ServiceAccount) RemainingDaysUntil(nowUnix int64) (int, error) {
	if sa.ExpirationDate == "" {
		return 0, fmt.Errorf("filter: ExpirationDate is empty %s", sa.UserName)
	}
	target, err := time.ParseInLocation(yyyymmddLayout, sa.ExpirationDate, time.UTC)
	if err != nil {
		return 0, fmt.Errorf("filter: invalid ExpirationDate format: %w", err)
	}
	remainingSeconds := target.Unix() - nowUnix
	remainingDays := int(remainingSeconds / secondsPerDay)
	if remainingDays == 0 && remainingSeconds <= 0 {
		remainingDays--
	}

	return remainingDays, nil
}

// FilterList processes the input JSON, calculates remaining days for each ServiceAccount,
// and returns the updated JSON. Uses sync.Pool for memory optimization.
func FilterList(original []byte) ([]byte, error) {
	if len(original) == 0 {
		return jsonAPI.Marshal(ServiceAccountList{})
	}

	list := listPool.Get().(*ServiceAccountList)
	list.Data = list.Data[:0]
	defer listPool.Put(list)

	if err := jsonAPI.Unmarshal(original, list); err != nil {
		return nil, fmt.Errorf("filter: decode service account list: %w", err)
	}

	// Use UTC midnight to compute how many full days remain from today.
	nowUnix := time.Now().UTC().Truncate(24 * time.Hour).Unix()
	for i := range list.Data {
		remainingDays, err := list.Data[i].RemainingDaysUntil(nowUnix)
		if err != nil {
			return nil, fmt.Errorf("filter: calculate remaining days for user %s: %w", list.Data[i].UserName, err)
		}
		list.Data[i].RemainingDays = strconv.Itoa(remainingDays)
	}

	filtered, err := jsonAPI.Marshal(list)
	if err != nil {
		return nil, fmt.Errorf("filter: failed to encode: %w", err)
	}
	return filtered, nil

}
