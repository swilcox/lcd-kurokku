package widget

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/steven/lcd-kurokku/internal/charset"
	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	"github.com/steven/lcd-kurokku/internal/metrics"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// BarStyle defines the rendering style for bar graphs
type BarStyle string

const (
	BarStyleBlocks BarStyle = "blocks" // HD44780: 0xFF full, custom chars for half/empty
	BarStyleASCII  BarStyle = "ascii"  // [=====>----]
	BarStyleSimple BarStyle = "simple" // ####
)

// BarWidget displays a horizontal bar graph
type BarWidget struct {
	BaseWidget
	redis        *redisclient.Client
	provider     metrics.Provider
	redisKey     string
	min          float64
	max          float64
	showValue    bool
	style        BarStyle
	sourceType   string
	emptyChar    display.CustomChar
	halfChar     display.CustomChar
	baseCharSlot int // First custom char slot; empty=slot, half=slot+1
}

// NewBarWidget creates a bar widget
func NewBarWidget(id string, cfg config.WidgetConfig, redis *redisclient.Client) (Widget, error) {
	// Convert charset.CustomChar to display.CustomChar
	var emptyChar, halfChar display.CustomChar
	for i := 0; i < 8; i++ {
		emptyChar[i] = charset.BarEmpty[i]
		halfChar[i] = charset.BarHalf[i]
	}

	w := &BarWidget{
		BaseWidget: NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
		redis:      redis,
		min:        0,
		max:        100,
		showValue:  false,
		style:      BarStyleBlocks,
		emptyChar:  emptyChar,
		halfChar:   halfChar,
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	return w, nil
}

// Configure sets up the bar widget
func (b *BarWidget) Configure(config map[string]interface{}) error {
	b.sourceType = GetString(config, "source", "system_cpu")
	b.min = GetFloat(config, "min", 0)
	b.max = GetFloat(config, "max", 100)
	b.showValue = GetBool(config, "show_value", false)

	styleStr := GetString(config, "style", "blocks")
	switch styleStr {
	case "blocks":
		b.style = BarStyleBlocks
	case "ascii":
		b.style = BarStyleASCII
	case "simple":
		b.style = BarStyleSimple
	default:
		b.style = BarStyleBlocks
	}

	// Parse source_config for Redis key
	if sourceConfig, ok := config["source_config"].(map[string]interface{}); ok {
		b.redisKey = GetString(sourceConfig, "key", "")
	}

	// Create provider based on source type
	switch b.sourceType {
	case "system_cpu":
		b.provider = metrics.NewCPUProvider()
		b.SetRefreshInterval(2 * time.Second)
	case "system_memory":
		b.provider = metrics.NewMemoryProvider()
		b.SetRefreshInterval(5 * time.Second)
	case "system_disk":
		mount := "/"
		if sourceConfig, ok := config["source_config"].(map[string]interface{}); ok {
			mount = GetString(sourceConfig, "mount", "/")
		}
		b.provider = metrics.NewDiskProvider(mount)
		b.SetRefreshInterval(30 * time.Second)
	case "redis":
		b.provider = nil // Will read from Redis directly
		b.SetRefreshInterval(time.Second)
	default:
		return fmt.Errorf("unknown source type: %s", b.sourceType)
	}

	return nil
}

// Render draws the bar graph to the buffer
func (b *BarWidget) Render(ctx context.Context, buf *display.Buffer) error {
	row, col, width, _ := b.Position()

	value, err := b.getValue(ctx)
	if err != nil {
		text := display.PadRight("ERR", width)
		buf.WriteAt(row, col, text)
		return nil
	}

	text := b.renderBar(value, width)
	buf.WriteAt(row, col, text)
	return nil
}

// getValue retrieves the current value from the configured source
func (b *BarWidget) getValue(ctx context.Context) (float64, error) {
	if b.provider != nil {
		metric, err := b.provider.Get(ctx)
		if err != nil {
			return 0, err
		}
		return metric.Value, nil
	}

	// Redis source
	if b.redis != nil && b.redisKey != "" {
		val, err := b.redis.Get(ctx, b.redisKey)
		if err != nil {
			return 0, err
		}
		return strconv.ParseFloat(val, 64)
	}

	return 0, fmt.Errorf("no data source configured")
}

// renderBar creates the bar graph string
func (b *BarWidget) renderBar(value float64, width int) string {
	// Clamp value to range
	if value < b.min {
		value = b.min
	}
	if value > b.max {
		value = b.max
	}

	// Calculate fill percentage
	fillPercent := (value - b.min) / (b.max - b.min)

	// Reserve space for value display if enabled
	barWidth := width
	var valueSuffix string
	if b.showValue {
		valueSuffix = fmt.Sprintf(" %3.0f%%", value)
		barWidth = width - len(valueSuffix)
		if barWidth < 3 {
			barWidth = 3
		}
	}

	var bar string
	switch b.style {
	case BarStyleBlocks:
		bar = b.renderBlocksBar(fillPercent, barWidth)
	case BarStyleASCII:
		bar = b.renderASCIIBar(fillPercent, barWidth)
	case BarStyleSimple:
		bar = b.renderSimpleBar(fillPercent, barWidth)
	default:
		bar = b.renderBlocksBar(fillPercent, barWidth)
	}

	return bar + valueSuffix
}

// renderBlocksBar renders using HD44780-compatible characters
func (b *BarWidget) renderBlocksBar(fillPercent float64, width int) string {
	// Full block uses 0xFF, empty and half use custom character slots
	const charFull = '█' // Maps to 0xFF in LCD charset
	charEmpty := rune(b.baseCharSlot)     // Custom character slot 0
	charHalf := rune(b.baseCharSlot + 1)  // Custom character slot 1

	fillWidth := fillPercent * float64(width)
	fullBlocks := int(fillWidth)
	partial := fillWidth - float64(fullBlocks)

	result := make([]rune, width)
	for i := 0; i < width; i++ {
		if i < fullBlocks {
			result[i] = charFull
		} else if i == fullBlocks && partial >= 0.5 {
			result[i] = charHalf
		} else {
			result[i] = charEmpty
		}
	}

	return string(result)
}

// GetCustomChars returns the custom characters needed by this widget
// Returns [empty, half] - assigned to consecutive slots
func (b *BarWidget) GetCustomChars() []display.CustomChar {
	if b.style == BarStyleBlocks {
		return []display.CustomChar{b.emptyChar, b.halfChar}
	}
	return nil
}

// SetCustomCharSlot sets the base CGRAM slot for this widget's custom characters
// empty=slot, half=slot+1
func (b *BarWidget) SetCustomCharSlot(slot int) {
	b.baseCharSlot = slot
}

// renderASCIIBar renders using ASCII characters with brackets
func (b *BarWidget) renderASCIIBar(fillPercent float64, width int) string {
	// Format: [=====>----]
	innerWidth := width - 2 // Account for brackets
	if innerWidth < 1 {
		innerWidth = 1
	}

	fillWidth := int(fillPercent * float64(innerWidth))
	emptyWidth := innerWidth - fillWidth

	result := "["
	if fillWidth > 0 {
		for i := 0; i < fillWidth-1; i++ {
			result += "="
		}
		result += ">"
	}
	for i := 0; i < emptyWidth; i++ {
		result += "-"
	}
	result += "]"

	return result
}

// renderSimpleBar renders using simple hash characters
func (b *BarWidget) renderSimpleBar(fillPercent float64, width int) string {
	fillWidth := int(fillPercent * float64(width))

	result := make([]rune, width)
	for i := 0; i < width; i++ {
		if i < fillWidth {
			result[i] = '#'
		} else {
			result[i] = ' '
		}
	}

	return string(result)
}
