package serviceaccount

import "io"

// Processor processes service account JSON streams.
type Processor interface {
	Process(r io.Reader, w io.Writer) error
}

type processor struct {
	calcThreshold   int64
	filterThreshold int64
}

type ServiceAccountList struct {
	Data []ServiceAccount `json:"data"`
}

type ServiceAccount struct {
	UserName    string `json:"UserName"`
	Name        string `json:"Name,omitempty"`
	Description string `json:"Description,omitempty"`

	ExpirationDate string `json:"ExpirationDate"`          // UTC date in YYYYMMDD format.
	RemainingDays  string `json:"RemainingDays,omitempty"` // Truncated full days before expiration.
}
