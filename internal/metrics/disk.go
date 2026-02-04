package metrics

import (
	"context"

	"github.com/shirou/gopsutil/v3/disk"
)

// DiskProvider provides disk usage metrics
type DiskProvider struct {
	mountPath string
}

// NewDiskProvider creates a new disk metrics provider for the given mount path
func NewDiskProvider(mountPath string) *DiskProvider {
	if mountPath == "" {
		mountPath = "/"
	}
	return &DiskProvider{
		mountPath: mountPath,
	}
}

// Name returns the provider name
func (p *DiskProvider) Name() string {
	return "disk"
}

// Get retrieves current disk usage percentage for the configured mount path
func (p *DiskProvider) Get(ctx context.Context) (Metric, error) {
	usage, err := disk.UsageWithContext(ctx, p.mountPath)
	if err != nil {
		return Metric{}, err
	}

	return Metric{
		Value: usage.UsedPercent,
		Min:   0,
		Max:   100,
		Unit:  "%",
		Label: "DISK",
	}, nil
}
