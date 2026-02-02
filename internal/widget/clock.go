package widget

import (
	"context"
	"fmt"
	"time"

	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// ClockWidget displays the current time
type ClockWidget struct {
	BaseWidget
	format   string
	location *time.Location
	center   bool
}

// NewClockWidget creates a clock widget factory function result
func NewClockWidget(id string, cfg config.WidgetConfig, _ *redisclient.Client) (Widget, error) {
	w := &ClockWidget{
		BaseWidget: NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
		format:     "15:04:05",
		center:     false,
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	return w, nil
}

// Configure sets up the clock widget
func (c *ClockWidget) Configure(config map[string]interface{}) error {
	c.format = GetString(config, "format", "15:04:05")
	c.center = GetBool(config, "center", false)

	// Parse timezone
	tzName := GetString(config, "timezone", "Local")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return fmt.Errorf("invalid timezone %q: %w", tzName, err)
	}
	c.location = loc

	// Set refresh interval based on format
	if containsSeconds(c.format) {
		c.SetRefreshInterval(time.Second)
	} else {
		c.SetRefreshInterval(time.Minute)
	}

	return nil
}

// Render draws the current time to the buffer
func (c *ClockWidget) Render(ctx context.Context, buf *display.Buffer) error {
	now := time.Now().In(c.location)
	text := now.Format(c.format)

	row, col, width, _ := c.Position()

	// Apply centering or padding
	if c.center {
		text = display.CenterText(text, width)
	} else {
		text = display.PadRight(text, width)
	}

	buf.WriteAt(row, col, text)
	return nil
}

// containsSeconds checks if the format string includes seconds
func containsSeconds(format string) bool {
	// Check for Go time format patterns that include seconds
	for _, pattern := range []string{"05", "5", "05.000", "05.999"} {
		for i := range format {
			if i+len(pattern) <= len(format) && format[i:i+len(pattern)] == pattern {
				return true
			}
		}
	}
	return false
}
