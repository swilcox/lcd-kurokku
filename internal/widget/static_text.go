package widget

import (
	"context"
	"time"

	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// StaticTextWidget displays fixed text
type StaticTextWidget struct {
	BaseWidget
	text   string
	center bool
}

// NewStaticTextWidget creates a static text widget
func NewStaticTextWidget(id string, cfg config.WidgetConfig, _ *redisclient.Client) (Widget, error) {
	w := &StaticTextWidget{
		BaseWidget: NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	// Static text never needs refresh
	w.SetRefreshInterval(time.Hour * 24)

	return w, nil
}

// Configure sets up the static text widget
func (s *StaticTextWidget) Configure(config map[string]interface{}) error {
	s.text = GetString(config, "text", "")
	s.center = GetBool(config, "center", false)
	return nil
}

// Render draws the static text to the buffer
func (s *StaticTextWidget) Render(ctx context.Context, buf *display.Buffer) error {
	row, col, width, height := s.Position()
	text := s.text

	if height > 1 {
		buf.WriteMultiline(row, col, width, height, text)
	} else {
		if s.center {
			text = display.CenterText(text, width)
		} else {
			text = display.PadRight(text, width)
		}
		buf.WriteAt(row, col, text)
	}

	return nil
}
