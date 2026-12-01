package model

type DependencyCheck struct {
	Ready   bool   `json:"ready"`
	Error   string `json:"error,omitempty"`
	Latency *int64 `json:"latency,omitempty"`
}
