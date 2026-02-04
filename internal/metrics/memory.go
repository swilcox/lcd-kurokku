package metrics

import (
	"context"

	"github.com/shirou/gopsutil/v3/mem"
)

// MemoryProvider provides memory usage metrics
type MemoryProvider struct{}

// NewMemoryProvider creates a new memory metrics provider
func NewMemoryProvider() *MemoryProvider {
	return &MemoryProvider{}
}

// Name returns the provider name
func (p *MemoryProvider) Name() string {
	return "memory"
}

// Get retrieves current memory usage percentage
func (p *MemoryProvider) Get(ctx context.Context) (Metric, error) {
	vmStat, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return Metric{}, err
	}

	return Metric{
		Value: vmStat.UsedPercent,
		Min:   0,
		Max:   100,
		Unit:  "%",
		Label: "MEM",
	}, nil
}
