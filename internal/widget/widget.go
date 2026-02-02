package widget

import (
	"context"
	"time"

	"github.com/steven/lcd-kurokku/internal/display"
)

// Widget represents a renderable element on the display
type Widget interface {
	// ID returns the widget's unique identifier
	ID() string

	// Configure sets up the widget with the provided config
	Configure(config map[string]interface{}) error

	// Position returns the widget's placement on the display
	Position() (row, col, width, height int)

	// Render draws the widget content into the buffer
	Render(ctx context.Context, buf *display.Buffer) error

	// RefreshInterval returns how often the widget should be re-rendered
	RefreshInterval() time.Duration
}

// BaseWidget provides common functionality for widgets
type BaseWidget struct {
	id       string
	row      int
	col      int
	width    int
	height   int
	interval time.Duration
}

// NewBaseWidget creates a base widget with the given parameters
func NewBaseWidget(id string, row, col, width, height int) BaseWidget {
	if height == 0 {
		height = 1
	}
	return BaseWidget{
		id:       id,
		row:      row,
		col:      col,
		width:    width,
		height:   height,
		interval: time.Second,
	}
}

// ID returns the widget ID
func (b *BaseWidget) ID() string {
	return b.id
}

// Position returns the widget position and dimensions
func (b *BaseWidget) Position() (row, col, width, height int) {
	return b.row, b.col, b.width, b.height
}

// RefreshInterval returns the widget's refresh interval
func (b *BaseWidget) RefreshInterval() time.Duration {
	return b.interval
}

// SetRefreshInterval sets the refresh interval
func (b *BaseWidget) SetRefreshInterval(d time.Duration) {
	b.interval = d
}

// GetString safely extracts a string from the config map
func GetString(config map[string]interface{}, key, defaultVal string) string {
	if v, ok := config[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return defaultVal
}

// GetInt safely extracts an int from the config map
func GetInt(config map[string]interface{}, key string, defaultVal int) int {
	if v, ok := config[key]; ok {
		switch n := v.(type) {
		case int:
			return n
		case float64:
			return int(n)
		case int64:
			return int(n)
		}
	}
	return defaultVal
}

// GetFloat safely extracts a float from the config map
func GetFloat(config map[string]interface{}, key string, defaultVal float64) float64 {
	if v, ok := config[key]; ok {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		case int64:
			return float64(n)
		}
	}
	return defaultVal
}

// GetBool safely extracts a bool from the config map
func GetBool(config map[string]interface{}, key string, defaultVal bool) bool {
	if v, ok := config[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return defaultVal
}
