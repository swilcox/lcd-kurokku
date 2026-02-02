package widget

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/steven/lcd-kurokku/internal/alert"
	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// alertManagerKey is used to pass the alert manager via config
const alertManagerKey = "__alert_manager__"

// AlertWidget displays alerts, cycling through them
type AlertWidget struct {
	BaseWidget
	alertManager    *alert.Manager
	showHeader      bool
	headerText      string
	defaultDuration time.Duration

	// Cycling state
	mu              sync.Mutex
	currentIndex    int
	currentAlertKey string
	showingSince    time.Time
}

// NewAlertWidget creates an alert widget
func NewAlertWidget(id string, cfg config.WidgetConfig, _ *redisclient.Client) (Widget, error) {
	w := &AlertWidget{
		BaseWidget:      NewBaseWidget(id, cfg.Row, cfg.Col, cfg.Width, cfg.Height),
		showHeader:      true,
		headerText:      "** ALERT **",
		defaultDuration: 5 * time.Second,
		currentIndex:    0,
		showingSince:    time.Now(),
	}

	if err := w.Configure(cfg.Config); err != nil {
		return nil, err
	}

	// Fast refresh to catch alert changes and cycle timing
	w.SetRefreshInterval(250 * time.Millisecond)

	return w, nil
}

// Configure sets up the alert widget
func (a *AlertWidget) Configure(config map[string]interface{}) error {
	a.showHeader = GetBool(config, "show_header", true)
	a.headerText = GetString(config, "header_text", "** ALERT **")

	// Default duration if alert doesn't specify one (in seconds)
	defaultSecs := GetFloat(config, "default_duration", 5.0)
	a.defaultDuration = time.Duration(defaultSecs * float64(time.Second))

	// Get alert manager if passed via config
	if mgr, ok := config[alertManagerKey]; ok {
		if am, ok := mgr.(*alert.Manager); ok {
			a.alertManager = am
		}
	}

	return nil
}

// SetAlertManager sets the alert manager (called by registry)
func (a *AlertWidget) SetAlertManager(mgr *alert.Manager) {
	a.alertManager = mgr
}

// Render draws the alert to the buffer
func (a *AlertWidget) Render(ctx context.Context, buf *display.Buffer) error {
	row, col, width, height := a.Position()

	if a.alertManager == nil {
		buf.WriteAt(row, col, display.PadRight("No alert source", width))
		return nil
	}

	alerts := a.alertManager.GetAlerts()
	if len(alerts) == 0 {
		buf.WriteAt(row, col, display.PadRight("No alerts", width))
		return nil
	}

	// Get current alert to display
	currentAlert := a.getCurrentAlert(alerts)
	if currentAlert == nil {
		buf.WriteAt(row, col, display.PadRight("No alerts", width))
		return nil
	}

	currentRow := row

	// Show header if enabled
	if a.showHeader && height > 1 {
		header := a.headerText
		// Show alert count if more than one
		if len(alerts) > 1 {
			header = a.headerText + " " + a.formatIndex(len(alerts))
		}
		buf.WriteAt(currentRow, col, display.CenterText(header, width))
		currentRow++
		height--
	}

	// Word-wrap the alert message to fit the display
	lines := display.WrapText(currentAlert.Message, width)
	for i, line := range lines {
		if i >= height {
			break
		}
		buf.WriteAt(currentRow+i, col, display.PadRight(line, width))
	}

	return nil
}

// getCurrentAlert returns the current alert to display, handling cycling
func (a *AlertWidget) getCurrentAlert(alerts []*alert.Alert) *alert.Alert {
	a.mu.Lock()
	defer a.mu.Unlock()

	if len(alerts) == 0 {
		return nil
	}

	// Ensure index is valid
	if a.currentIndex >= len(alerts) {
		a.currentIndex = 0
		a.showingSince = time.Now()
	}

	currentAlert := alerts[a.currentIndex]

	// Check if current alert was removed (key changed)
	if a.currentAlertKey != "" && a.currentAlertKey != currentAlert.Key {
		// Alert changed, find it or reset
		found := false
		for i, alt := range alerts {
			if alt.Key == a.currentAlertKey {
				a.currentIndex = i
				currentAlert = alt
				found = true
				break
			}
		}
		if !found {
			// Previous alert was removed, reset
			a.currentIndex = 0
			a.showingSince = time.Now()
			currentAlert = alerts[0]
		}
	}

	// Check if it's time to cycle to next alert
	displayDuration := a.defaultDuration
	if currentAlert.DisplayDuration > 0 {
		displayDuration = time.Duration(currentAlert.DisplayDuration * float64(time.Second))
	}

	if time.Since(a.showingSince) >= displayDuration {
		// Advance to next alert
		a.currentIndex = (a.currentIndex + 1) % len(alerts)
		a.showingSince = time.Now()
		currentAlert = alerts[a.currentIndex]
	}

	a.currentAlertKey = currentAlert.Key
	return currentAlert
}

// formatIndex formats the current position indicator (e.g., "1/3")
func (a *AlertWidget) formatIndex(total int) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return fmt.Sprintf("%d/%d", a.currentIndex+1, total)
}

// HasAlert returns true if there's an active alert
func (a *AlertWidget) HasAlert() bool {
	if a.alertManager == nil {
		return false
	}
	return a.alertManager.HasAlerts()
}
