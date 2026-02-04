package metrics

import (
	"context"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
)

// Shared CPU metrics cache to avoid multiple widgets interfering with gopsutil's
// global state when using interval=0
var (
	cpuCache      float64
	cpuCacheMu    sync.RWMutex
	cpuCacheTime  time.Time
	cpuCacheTTL   = 500 * time.Millisecond
)

// CPUProvider provides CPU usage metrics
type CPUProvider struct{}

// NewCPUProvider creates a new CPU metrics provider
func NewCPUProvider() *CPUProvider {
	return &CPUProvider{}
}

// Name returns the provider name
func (p *CPUProvider) Name() string {
	return "cpu"
}

// Get retrieves current CPU usage percentage
func (p *CPUProvider) Get(ctx context.Context) (Metric, error) {
	// Check cache first
	cpuCacheMu.RLock()
	if time.Since(cpuCacheTime) < cpuCacheTTL {
		value := cpuCache
		cpuCacheMu.RUnlock()
		return Metric{
			Value: value,
			Min:   0,
			Max:   100,
			Unit:  "%",
			Label: "CPU",
		}, nil
	}
	cpuCacheMu.RUnlock()

	// Cache miss - get fresh measurement with a short interval for accuracy
	// Using 200ms gives accurate readings without blocking too long
	percentages, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false)
	if err != nil {
		return Metric{}, err
	}

	value := 0.0
	if len(percentages) > 0 {
		value = percentages[0]
	}

	// Update cache
	cpuCacheMu.Lock()
	cpuCache = value
	cpuCacheTime = time.Now()
	cpuCacheMu.Unlock()

	return Metric{
		Value: value,
		Min:   0,
		Max:   100,
		Unit:  "%",
		Label: "CPU",
	}, nil
}
