package serviceaccount

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"
	"time"
)

func buildJSONPayload(minSize int) []byte {
	item := []byte(`{"UserName":"user","ExpirationDate":"20261231"}`)
	buf := bytes.NewBufferString(`{"data":[`)
	for buf.Len() < minSize-80 {
		if buf.Len() > len(`{"data":[`) {
			buf.WriteByte(',')
		}
		buf.Write(item)
	}
	buf.WriteString(`]}`)
	return buf.Bytes()
}

func TestParseYYYYMMDDToUnix(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{"valid date", "20261231", time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC).Unix(), false},
		{"invalid separator", "2026-12-31", 0, true},
		{"invalid month", "20261301", 0, true},
		{"invalid day", "20250230", 0, true},
		{"zero day", "20250100", 0, true},
		{"too short", "202501", 0, true},
		{"non-digit", "20250A01", 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseYYYYMMDDToUnix(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestFilterListStream_ContinueOnBadRecord(t *testing.T) {
	input := []byte(`{"data":[{"UserName":"good-user","ExpirationDate":"20261231"},{"UserName":"bad-user","ExpirationDate":"2026-12-31"}]}`)

	var out bytes.Buffer
	err := FilterListStream(bytes.NewReader(input), &out)
	if err != nil {
		t.Fatalf("FilterListStream returned error for bad record strategy: %v", err)
	}

	var list ServiceAccountList
	if err := json.Unmarshal(out.Bytes(), &list); err != nil {
		t.Fatalf("failed to unmarshal stream output: %v", err)
	}

	if len(list.Data) != 2 {
		t.Fatalf("expected 2 records, got %d", len(list.Data))
	}

	if list.Data[0].UserName != "good-user" {
		t.Fatalf("expected first record to be good-user, got %q", list.Data[0].UserName)
	}
	if list.Data[0].RemainingDays == "" {
		t.Fatal("expected first record RemainingDays to be populated")
	}

	if list.Data[1].UserName != "bad-user" {
		t.Fatalf("expected second record to be bad-user, got %q", list.Data[1].UserName)
	}
	if list.Data[1].RemainingDays != "-1" {
		t.Fatalf("expected bad record RemainingDays to be -1, got %q", list.Data[1].RemainingDays)
	}
}

// BenchmarkFilterListStream Simulate stream processing,
// measuring memory usage and performance
func BenchmarkFilterListStream_ManyJSON(b *testing.B) {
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

	w := io.Discard // only count processing time and memory, ignore io time

	for b.Loop() {
		r := bytes.NewReader(original)
		if err := FilterListStream(r, w); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFilterListStream_LargeJSON(b *testing.B) {
	massSAs := generateLargeJSON(10000) //

	for b.Loop() {
		r := bytes.NewReader(massSAs)
		w := io.Discard // only count processing time and memory,ignore io time

		err := FilterListStream(r, w)
		if err != nil {
			b.Fatal(err)
		}
	}
}
