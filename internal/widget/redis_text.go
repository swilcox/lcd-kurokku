package widget

import (
	"context"
	"time"

	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// RedisTextWidget displays text from a Redis key
type RedisTextWidget struct {
	BaseWidget
	redis       *redisclient.Client
	key         string
	defaultText string
	center      bool
	wordWrap    bool
}

// NewRedisTextWidget creates a Redis text widget
func NewRedisTextWidget(id string, cfg config.WidgetConfig, redis *redisclient.Client) (Widget, error) {
	w := &RedisTextWidget{
		BaseWidget: NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
		redis:      redis,
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	return w, nil
}

// Configure sets up the Redis text widget
func (r *RedisTextWidget) Configure(config map[string]interface{}) error {
	r.key = GetString(config, "key", "")
	r.defaultText = GetString(config, "default", "")
	r.center = GetBool(config, "center", false)
	r.wordWrap = GetBool(config, "word_wrap", false)

	// Refresh interval for Redis polling
	intervalMs := GetInt(config, "refresh_ms", 1000)
	r.SetRefreshInterval(time.Duration(intervalMs) * time.Millisecond)

	return nil
}

// Render draws the Redis value to the buffer
func (r *RedisTextWidget) Render(ctx context.Context, buf *display.Buffer) error {
	row, col, width, height := r.Position()

	text := r.defaultText

	// Try to fetch from Redis
	if r.redis != nil && r.key != "" {
		if val, err := r.redis.Get(ctx, r.key); err == nil {
			text = val
		}
	}

	if height > 1 {
		if r.wordWrap {
			lines := display.WrapText(text, width)
			for i, line := range lines {
				if i >= height {
					break
				}
				buf.WriteAt(row+i, col, display.PadRight(line, width))
			}
		} else {
			buf.WriteMultiline(row, col, width, height, text)
		}
	} else {
		if r.center {
			text = display.CenterText(text, width)
		} else {
			text = display.PadRight(text, width)
		}
		buf.WriteAt(row, col, text)
	}

	return nil
}
