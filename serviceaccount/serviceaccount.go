package serviceaccount

import (
	"bytes"
	"io"
)

const (
	defaultCalcThreshold   = 1 << 20   // 1 MiB
	defaultFilterThreshold = 100 << 20 // 100 MiB
)

// NewProcessor returns a processor for stream-based service account filtering.
//
// It supports an optional functional-options configuration:
//
//	processor := serviceaccount.NewProcessor()
//	processor := serviceaccount.NewProcessor(serviceaccount.WithThresholds(...))
func NewProcessor(opts ...ProcessorOption) *processor {
	p := &processor{
		calcThreshold:   int64(defaultCalcThreshold),
		filterThreshold: int64(defaultFilterThreshold),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}
	return p
}

// ProcessorOption configures a Processor.
type ProcessorOption func(*processor)

// WithThresholds sets thresholds used by the processor.
func WithThresholds(calcThreshold, filterThreshold int64) ProcessorOption {
	return func(p *processor) {
		if calcThreshold > 0 {
			p.calcThreshold = calcThreshold
		}
		if filterThreshold > 0 {
			p.filterThreshold = filterThreshold
		}
	}
}

// SetThresholds updates the size thresholds used by the processor.
// calcThreshold is the boundary for CalcRemainingDays, and filterThreshold is
// the boundary for FilterList vs FilterListStream.
func (p *processor) SetThresholds(calcThreshold, filterThreshold int64) *processor {
	WithThresholds(calcThreshold, filterThreshold)(p)
	return p
}

// Process implements StreamProcessor by choosing the best path for the input size.
// Small inputs use CalcRemainingDays, 
// mid-sized inputs use FilterList,
// large inputs stream through FilterListStream.
func (p processor) Process(r io.Reader, w io.Writer) error {
	probe := &bytes.Buffer{}
	n, err := io.CopyN(probe, r, p.calcThreshold+1)
	if err != nil && err != io.EOF {
		return err
	}

	// Case 1 Small: Calc RemainingDays for small payloads <= calcThreshold.
	if n <= p.calcThreshold {
		calculated, err := CalcRemainingDays(probe.Bytes())
		if err != nil {
			return err
		}
		_, err = w.Write(calculated)
		return err
	}

	// Case 2 Medium: Filter payloads if size > calcThreshold and size <= filterThreshold.
	// continue to read the rest from buffer and decide if stream processing is needed.
	buf := bytes.NewBuffer(probe.Bytes())
	total := int64(n)
	tmp := make([]byte, 32<<10)
	for total <= p.filterThreshold {
		m, readErr := r.Read(tmp)
		if m > 0 {
			buf.Write(tmp[:m])
			total += int64(m)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if total <= p.filterThreshold {
		out, err := FilterList(buf.Bytes())
		if err != nil {
			return err
		}
		_, err = w.Write(out)
		return err
	}

	// Case 3 Large: Stream Processor for huge payload > filterThreshold
	stream := io.MultiReader(bytes.NewReader(buf.Bytes()), r)
	return FilterListStream(stream, w)
}
