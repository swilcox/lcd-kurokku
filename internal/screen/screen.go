package screen

import (
	"context"
	"time"

	"github.com/steven/lcd-kurokku/internal/display"
	"github.com/steven/lcd-kurokku/internal/widget"
)

// Screen represents a display screen with widgets
type Screen struct {
	id        string
	duration  time.Duration
	condition Condition
	cron      *CronSchedule
	widgets   []widget.Widget
}

// NewScreen creates a new screen
func NewScreen(id string, durationMs int, condition Condition, cronExpr string, widgets []widget.Widget) *Screen {
	cron, _ := ParseCron(cronExpr) // Ignore parse errors, nil means always active
	return &Screen{
		id:        id,
		duration:  time.Duration(durationMs) * time.Millisecond,
		condition: condition,
		cron:      cron,
		widgets:   widgets,
	}
}

// ID returns the screen identifier
func (s *Screen) ID() string {
	return s.id
}

// Duration returns how long the screen should be displayed
func (s *Screen) Duration() time.Duration {
	return s.duration
}

// ShouldDisplay checks if the screen's condition and schedule are met
func (s *Screen) ShouldDisplay(ctx context.Context) bool {
	// Check cron schedule first
	if s.cron != nil && !s.cron.Matches(time.Now()) {
		return false
	}

	// Then check condition
	if s.condition == nil {
		return true
	}
	result := s.condition.Evaluate(ctx)
	return result
}

// Widgets returns the screen's widgets
func (s *Screen) Widgets() []widget.Widget {
	return s.widgets
}

// Render draws all widgets to the buffer
func (s *Screen) Render(ctx context.Context, buf *display.Buffer) error {
	for _, w := range s.widgets {
		if err := w.Render(ctx, buf); err != nil {
			return err
		}
	}
	return nil
}

// MinRefreshInterval returns the shortest refresh interval among all widgets
func (s *Screen) MinRefreshInterval() time.Duration {
	if len(s.widgets) == 0 {
		return time.Second
	}

	min := s.widgets[0].RefreshInterval()
	for _, w := range s.widgets[1:] {
		if w.RefreshInterval() < min {
			min = w.RefreshInterval()
		}
	}

	return min
}
