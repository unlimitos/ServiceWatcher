package checks

import "context"

// Result chứa kết quả probe
type Result struct {
	Timestamp int64
	Target    string
	Type      string // "icmp","tcp","udp",...
	Port      int
	RTTMs     float64
	Success   bool
	Error     string
	Raw       string
	Meta      map[string]interface{}
}

// Checker là interface mọi check phải implement
type Checker interface {
	// ID tên/loại check
	ID() string
	// Run thực hiện probe; ctx để timeout/cancel
	Run(ctx context.Context, target string, port int, opts map[string]interface{}) (Result, error)
}
