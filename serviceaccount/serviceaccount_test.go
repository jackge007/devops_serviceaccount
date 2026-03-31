package serviceaccount

import (
	"bytes"
	"testing"
)

func TestProcessor_Process_SizeDispatch(t *testing.T) {
	tests := []struct {
		name       string
		inputSize  int
		expectedFn func([]byte) ([]byte, error)
	}{
		{"small uses CalcRemainingDays", 1 << 20, CalcRemainingDays},
		{"medium uses FilterList", (1 << 20) + 100, FilterList},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := buildJSONPayload(tc.inputSize)
			processor := NewProcessor()
			var outBuf bytes.Buffer
			if err := processor.Process(bytes.NewReader(input), &outBuf); err != nil {
				t.Fatalf("Process() error = %v", err)
			}

			expected, err := tc.expectedFn(input)
			if err != nil {
				t.Fatalf("expectedFn() error = %v", err)
			}
			if !bytes.Equal(outBuf.Bytes(), expected) {
				t.Fatalf("output mismatch for %s", tc.name)
			}
		})
	}
}

func TestProcessor_SetThresholds(t *testing.T) {
	input := buildJSONPayload((1 << 20) + 100)
	processor := NewProcessor().SetThresholds(2<<20, 100<<20)
	var outBuf bytes.Buffer
	if err := processor.Process(bytes.NewReader(input), &outBuf); err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	expected, err := CalcRemainingDays(input)
	if err != nil {
		t.Fatalf("CalcRemainingDays() error = %v", err)
	}
	if !bytes.Equal(outBuf.Bytes(), expected) {
		t.Fatal("custom threshold processor did not use CalcRemainingDays path")
	}
}
