package serviceaccount

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	jsoniter "github.com/json-iterator/go" //Try third-party library for better performance
)

const (
	YYYYMMDD      = "20060102"   // UTC date format without separators
	secondsPerDay = 60 * 60 * 24 // UTC day delta calculation
)

var (
	jsonAPI         = jsoniter.ConfigCompatibleWithStandardLibrary
	emptyListRaw    = []byte(`{"data":[]}`)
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
		return 0, errors.New("ExpirationDate is empty")
	}
	target, err := time.ParseInLocation(YYYYMMDD, sa.ExpirationDate, time.UTC)
	if err != nil {
		return 0, fmt.Errorf("invalid ExpirationDate format: %w", err)
	}
	remainingSeconds := (target.Unix() - nowUnix)
	remainingDays := int(remainingSeconds / secondsPerDay)
	if remainingDays == 0 && remainingSeconds <= 0 {
		remainingDays = remainingDays - 1 // Already expired even less than 24 hours
	}

	return remainingDays, nil
}

func FilterList(original []byte) ([]byte, error) {
	list := listPool.Get().(*ServiceAccountList)
	list.Data = list.Data[:0]
	defer listPool.Put(list)

	if err := jsonAPI.Unmarshal(original, list); err != nil {
		// Decode failure is fatal; do not return potentially invalid application output.
		return nil, fmt.Errorf("filter: ServiceAccountList decode error: %w", err)
	}

	// Use UTC midnight to compute how many full days remain from today.
	nowUnix := time.Now().UTC().Truncate(24 * time.Hour).Unix()
	for i := range list.Data {
		remainingDays, err := list.Data[i].RemainingDaysUntil(nowUnix)
		if err != nil {

			// Plan A fail-fast
			return nil, fmt.Errorf("failed to filter user %s: %w", list.Data[i].UserName, err)

			// Plan B Log exception and continue
			// log.Printf("remainingDays: failed to filter user %s: %v", list.Data[i].UserName, err)
			// list.Data[i].RemainingDays = "error"
			// continue

		}
		list.Data[i].RemainingDays = strconv.Itoa(remainingDays)
	}

	filtered, err := jsonAPI.Marshal(list)
	if err != nil {
		return nil, fmt.Errorf("filter: failed to encode: %w", err)
	}
	return filtered, nil

}
