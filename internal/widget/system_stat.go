package widget

import (
	"context"
	"fmt"
	"time"

	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	"github.com/steven/lcd-kurokku/internal/metrics"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// SystemStatWidget displays system metrics as text
type SystemStatWidget struct {
	BaseWidget
	provider metrics.Provider
	label    bool
	center   bool
}

// NewSystemStatWidget creates a system stat widget
func NewSystemStatWidget(id string, cfg config.WidgetConfig, _ *redisclient.Client) (Widget, error) {
	w := &SystemStatWidget{
		BaseWidget: NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
		label:      true,
		center:     false,
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	return w, nil
}

// Configure sets up the system stat widget
func (s *SystemStatWidget) Configure(config map[string]interface{}) error {
	statType := GetString(config, "stat", "cpu")
	mount := GetString(config, "mount", "/")
	s.label = GetBool(config, "label", true)
	s.center = GetBool(config, "center", false)

	// Create the appropriate provider
	switch statType {
	case "cpu":
		s.provider = metrics.NewCPUProvider()
		s.SetRefreshInterval(2 * time.Second)
	case "memory":
		s.provider = metrics.NewMemoryProvider()
		s.SetRefreshInterval(5 * time.Second)
	case "disk":
		s.provider = metrics.NewDiskProvider(mount)
		s.SetRefreshInterval(30 * time.Second)
	default:
		return fmt.Errorf("unknown stat type: %s", statType)
	}

	return nil
}

// Render draws the system stat to the buffer
func (s *SystemStatWidget) Render(ctx context.Context, buf *display.Buffer) error {
	row, col, width, _ := s.Position()

	metric, err := s.provider.Get(ctx)
	if err != nil {
		text := display.PadRight("ERR", width)
		buf.WriteAt(row, col, text)
		return nil
	}

	var text string
	if s.label {
		text = fmt.Sprintf("%s: %.0f%s", metric.Label, metric.Value, metric.Unit)
	} else {
		text = fmt.Sprintf("%.0f%s", metric.Value, metric.Unit)
	}

	if s.center {
		text = display.CenterText(text, width)
	} else {
		text = display.PadRight(text, width)
	}

	buf.WriteAt(row, col, text)
	return nil
}
