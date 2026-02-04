package metrics

import "context"

// Metric represents a system measurement
type Metric struct {
	Value float64
	Min   float64
	Max   float64
	Unit  string
	Label string
}

// Provider retrieves system metrics
type Provider interface {
	// Get retrieves the current metric value
	Get(ctx context.Context) (Metric, error)
	// Name returns the provider name
	Name() string
}
