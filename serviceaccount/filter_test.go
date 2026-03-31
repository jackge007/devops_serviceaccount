package serviceaccount

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemainingDaysUntil(t *testing.T) {
	nowUnix := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).Unix()

	tests := []struct {
		name        string
		expiration  string
		wantDays    int
		wantErr     bool
		errContains string
	}{
		{"today", "20250101", -1, false, ""},
		{"tomorrow", "20250102", 1, false, ""},
		{"yesterday", "20241231", -1, false, ""},
		{"invalid format", "2025-01-01", 0, true, "invalid ExpirationDate format"},
		{"empty expiration", "", 0, true, "ExpirationDate is empty"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			days, err := (&ServiceAccount{ExpirationDate: tc.expiration}).RemainingDaysUntil(nowUnix)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errContains)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantDays, days)
		})
	}
}

func TestFilterList(t *testing.T) {
	t.Run("empty payload returns empty list", func(t *testing.T) {
		out, err := FilterList(nil)
		require.NoError(t, err)

		var list ServiceAccountList
		require.NoError(t, json.Unmarshal(out, &list))
		assert.Empty(t, list.Data)
	})

	t.Run("invalid json returns error", func(t *testing.T) {
		out, err := FilterList([]byte(`{invalid-json}`))
		require.Error(t, err)
		assert.Nil(t, out)
	})

	t.Run("invalid expiration date returns error", func(t *testing.T) {
		input := `{"data":[{"UserName":"bob","ExpirationDate":"2025-01-01"}]}`
		_, err := FilterList([]byte(input))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid ExpirationDate format")
	})

	t.Run("empty expiration date returns error", func(t *testing.T) {
		input := `{"data":[{"UserName":"charlie","ExpirationDate":""}]}`
		_, err := FilterList([]byte(input))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ExpirationDate is empty")
	})

	t.Run("valid expiration date populates remaining days", func(t *testing.T) {
		now := time.Now().UTC().Truncate(24 * time.Hour)
		tomorrow := now.AddDate(0, 0, 1).Format("20060102")
		input := []byte(fmt.Sprintf(`{"data":[{"UserName":"alice","ExpirationDate":"%s"}]}`, tomorrow))

		out, err := FilterList(input)
		require.NoError(t, err)

		var list ServiceAccountList
		require.NoError(t, json.Unmarshal(out, &list))
		require.Len(t, list.Data, 1)
		assert.Equal(t, "alice", list.Data[0].UserName)

		days, err := strconv.Atoi(list.Data[0].RemainingDays)
		require.NoError(t, err)
		assert.Equal(t, 1, days)
	})
}

func BenchmarkFilterList_ManyJSON(b *testing.B) {
	// mocked input
	original := []byte(`{
		"data": [
			{
				"Name": "svc-1",
				"ExpirationDate": "20261231",
				"UserName": "user1"
			},
			{
				"Name": "svc-2",
				"ExpirationDate": "20260101",
				"UserName": "user2"
			}
		]
	}`)

	var filtered []byte
	var err error
	// exclude duration of data initialization

	// rerun b.N times
	for b.Loop() {
		filtered, err = FilterList(original)
	}
	_, _ = filtered, err
}

func BenchmarkFilterList_LargeJSON(b *testing.B) {
	massSAs := generateLargeJSON(10000)

	var filtered []byte
	var err error
	// exclude duration of data initialization
	for b.Loop() {
		filtered, err = FilterList(massSAs)
		if err != nil {
			b.Fatal(err)
		}
	}
	_, _ = filtered, err
}
