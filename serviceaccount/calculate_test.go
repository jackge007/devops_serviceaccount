package serviceaccount

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"
)

// Shared benchmark helper for calculate_test.go, filter_test.go and stream _test.go.
func generateLargeJSON(count int) []byte {
	var buf bytes.Buffer
	buf.WriteString(`{"data":[`)
	for i := range count {
		if i > 0 {
			buf.WriteByte(',')
		}
		fmt.Fprintf(
			&buf,
			`{
				"UserName":"user_%d",
				"Name":"Name_%d",
				"Description":"desc",
				"ExpirationDate":"20261231"
			}`,
			i, i)
	}
	buf.WriteString(`]}`)
	return buf.Bytes()
}

// Simple Unit Test: Table Driven Test
func TestCalcRemainingDays_Basic(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name      string
		input     []byte
		wantErr   bool
		wantEmpty bool
		wantLen   int
		check     func(t *testing.T, data []ServiceAccount)
	}{
		{
			name:      "empty input returns empty list",
			input:     nil,
			wantErr:   false,
			wantEmpty: true,
		},
		{
			name:    "invalid json returns error",
			input:   []byte(`{invalid-json}`),
			wantErr: true,
		},
		{
			name:    "invalid date format returns error",
			input:   []byte(`{"data":[{"expirationDate":"2023-01-01"}]}`),
			wantErr: true,
		},
		{
			name: "expired yesterday",
			input: fmt.Appendf(nil, `{"data":[{"expirationDate":"%s"}]}`,
				now.AddDate(0, 0, -1).Format("20060102")),
			wantErr: false,
			wantLen: 1,
			check: func(t *testing.T, data []ServiceAccount) {
				days, err := strconv.Atoi(data[0].RemainingDays)
				if err != nil {
					t.Fatalf("expecting integer remainingDays, got: %v", err)
				}
				if days >= 0 {
					t.Fatalf("expecting negative RemainingDays, got %d", days)
				}
			},
		},
		{
			name: "expires tomorrow",
			input: fmt.Appendf(nil, `{"data":[{"expirationDate":"%s"}]}`,
				now.AddDate(0, 0, 1).Format("20060102")),
			wantErr: false,
			wantLen: 1,
			check: func(t *testing.T, data []ServiceAccount) {
				days, err := strconv.Atoi(data[0].RemainingDays)
				if err != nil {
					t.Fatalf("expecting integer remainingDays, got: %v", err)
				}
				if days < 0 {
					t.Fatalf("expecting non-negative RemainingDays, got %d", days)
				}
			},
		},
		{
			name: "multiple records",
			input: fmt.Appendf(nil, `{"data":[{"expirationDate":"%s"},{"expirationDate":"%s"}]}`,
				now.Format("20060102"), now.AddDate(0, 0, 5).Format("20060102")),
			wantErr: false,
			wantLen: 2,
			check: func(t *testing.T, data []ServiceAccount) {
				for i, sa := range data {
					if sa.RemainingDays == "" {
						t.Fatalf("record %d has empty RemainingDays", i)
					}
					if _, err := strconv.Atoi(sa.RemainingDays); err != nil {
						t.Fatalf("record %d RemainingDays is not integer: %v", i, err)
					}
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotBytes, err := CalcRemainingDays(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("CalcRemainingDays() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}

			var list ServiceAccountList
			if err := json.Unmarshal(gotBytes, &list); err != nil {
				t.Fatalf("failed to unmarshal result: %v", err)
			}

			if tc.wantEmpty {
				if len(list.Data) != 0 {
					t.Fatalf("expected empty data, got %d records", len(list.Data))
				}
				return
			}

			if tc.wantLen != 0 && len(list.Data) != tc.wantLen {
				t.Fatalf("expected %d records, got %d", tc.wantLen, len(list.Data))
			}
			if tc.check != nil {
				tc.check(t, list.Data)
			}
		})
	}
}

// This is a simple fixed-value test example
// Only when your function supports passing in a fixed "current time" parameter
// will this kind of test be fully reliable
func TestCalcRemainingDays_DeepChecks(t *testing.T) {
	input := []byte(`{"data":[{"expirationDate":"20991231"}]}`)
	got, err := CalcRemainingDays(input)
	if err != nil {
		t.Fatal(err)
	}

	var list ServiceAccountList
	json.Unmarshal(got, &list)

	if list.Data[0].ExpirationDate != "20991231" {
		t.Errorf("ExpirationDate was modified, got %s, want %s",
			list.Data[0].ExpirationDate, "20991231")
	}
}

// Benchmark：Perf Test
func BenchmarkCalcRemainingDays_ManyJSON(b *testing.B) {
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

	var calculated []byte
	var err error
	// exclude duration of data initialization

	// rerun b.N times
	for b.Loop() {
		calculated, err = CalcRemainingDays(original)
	}
	_, _ = calculated, err
}

func BenchmarkCalcRemainingDays_LargeJSON(b *testing.B) {
	massSAs := generateLargeJSON(10000)

	var filtered []byte
	var err error
	// exclude duration of data initialization
	for b.Loop() {
		filtered, err = CalcRemainingDays(massSAs)
		if err != nil {
			b.Fatal(err)
		}
	}
	_, _ = filtered, err
}
