package widget

import (
	"context"
	"time"

	"github.com/steven/lcd-kurokku/internal/charset"
	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// IconWidget displays a custom character icon
type IconWidget struct {
	BaseWidget
	iconName   string
	customChar display.CustomChar
	hasIcon    bool
	slot       int // Assigned CGRAM slot (0-7)
}

// NewIconWidget creates an icon widget
func NewIconWidget(id string, cfg config.WidgetConfig, _ *redisclient.Client) (Widget, error) {
	w := &IconWidget{
		BaseWidget: NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	// Icons are static, no need to refresh often
	w.SetRefreshInterval(time.Hour)

	return w, nil
}

// Configure sets up the icon widget
func (i *IconWidget) Configure(config map[string]interface{}) error {
	i.iconName = GetString(config, "icon", "")

	// Look up the icon
	if icon, ok := charset.GetIcon(i.iconName); ok {
		// Convert charset.CustomChar to display.CustomChar
		for j := 0; j < 8; j++ {
			i.customChar[j] = icon[j]
		}
		i.hasIcon = true
	}

	return nil
}

// Render draws the icon to the buffer
func (i *IconWidget) Render(ctx context.Context, buf *display.Buffer) error {
	row, col, _, _ := i.Position()

	if i.hasIcon {
		// Write the character code for our assigned slot
		buf.WriteAt(row, col, string(rune(i.slot)))
	} else {
		buf.WriteAt(row, col, "?")
	}

	return nil
}

// GetCustomChars returns the custom character for this icon
func (i *IconWidget) GetCustomChars() []display.CustomChar {
	if i.hasIcon {
		return []display.CustomChar{i.customChar}
	}
	return nil
}

// SetCustomCharSlot sets the CGRAM slot assigned to this icon
func (i *IconWidget) SetCustomCharSlot(slot int) {
	i.slot = slot
}
