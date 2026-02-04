package screen

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/steven/lcd-kurokku/internal/alert"
	"github.com/steven/lcd-kurokku/internal/config"
	"github.com/steven/lcd-kurokku/internal/display"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
	"github.com/steven/lcd-kurokku/internal/widget"
)

// Manager handles screen cycling and rendering
type Manager struct {
	display          display.Display
	screens          []*Screen
	currentIndex     int
	widgetRegistry   *widget.Registry
	conditionFactory *ConditionFactory
	redis            *redisclient.Client
	buffer           *display.Buffer
	lastScreenID     string // Track screen changes for custom char uploads

	mu            sync.RWMutex
	stopChan      chan struct{}
	configUpdate  chan *config.Config
	forceRefresh  chan struct{}
}

// NewManager creates a screen manager
func NewManager(disp display.Display, redis *redisclient.Client) *Manager {
	dims := disp.GetDimensions()
	return &Manager{
		display:          disp,
		widgetRegistry:   widget.NewRegistry(redis),
		conditionFactory: NewConditionFactory(redis),
		redis:            redis,
		buffer:           display.NewBuffer(dims.Width, dims.Height),
		stopChan:         make(chan struct{}),
		configUpdate:     make(chan *config.Config, 1),
		forceRefresh:     make(chan struct{}, 1),
	}
}

// SetAlertManager configures the alert manager for alert widgets and conditions
func (m *Manager) SetAlertManager(mgr *alert.Manager) {
	m.widgetRegistry.SetAlertManager(mgr)
	m.conditionFactory.SetAlertManager(mgr)
}

// ForceRefresh triggers an immediate re-evaluation of screen conditions
// This should be called when external state changes (e.g., alerts)
func (m *Manager) ForceRefresh() {
	select {
	case m.forceRefresh <- struct{}{}:
	default:
		// Channel full, refresh already pending
	}
}

// LoadConfig initializes screens from configuration
func (m *Manager) LoadConfig(cfg *config.Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	screens := make([]*Screen, 0, len(cfg.Screens))

	for _, screenCfg := range cfg.Screens {
		// Create widgets for this screen
		widgets, err := m.widgetRegistry.CreateAll(screenCfg.Widgets)
		if err != nil {
			return err
		}

		// Create condition if specified
		var condition Condition
		if screenCfg.Condition != nil {
			condition = m.conditionFactory.Create(screenCfg.Condition)
		}

		screen := NewScreen(screenCfg.ID, screenCfg.DurationMs, condition, screenCfg.Cron, widgets)
		screens = append(screens, screen)
	}

	m.screens = screens
	m.currentIndex = 0
	m.lastScreenID = "" // Reset to force custom char upload on first render

	log.Printf("Loaded %d screens", len(screens))
	return nil
}

// UpdateConfig handles live configuration updates
func (m *Manager) UpdateConfig(cfg *config.Config) {
	select {
	case m.configUpdate <- cfg:
	default:
		// Channel full, skip this update
	}
}

// Run starts the screen cycling loop
func (m *Manager) Run(ctx context.Context) error {
	if len(m.screens) == 0 {
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-m.stopChan:
			return nil
		case cfg := <-m.configUpdate:
			if err := m.LoadConfig(cfg); err != nil {
				log.Printf("Failed to reload config: %v", err)
			}
		default:
			m.runCurrentScreen(ctx)
		}
	}
}

// runCurrentScreen displays the current screen for its duration
func (m *Manager) runCurrentScreen(ctx context.Context) {
	m.mu.RLock()
	if len(m.screens) == 0 {
		m.mu.RUnlock()
		time.Sleep(100 * time.Millisecond)
		return
	}

	screen := m.screens[m.currentIndex]
	m.mu.RUnlock()

	// Check if screen should be displayed
	shouldDisplay := screen.ShouldDisplay(ctx)
	log.Printf("Screen %s: shouldDisplay=%v", screen.ID(), shouldDisplay)
	if !shouldDisplay {
		m.advanceScreen()
		return
	}

	// Calculate timing
	screenDuration := screen.Duration()
	refreshInterval := screen.MinRefreshInterval()
	screenStart := time.Now()

	// Use a ticker for consistent refresh timing
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()

	// Render immediately, then on each tick
	m.renderScreen(ctx, screen)

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case cfg := <-m.configUpdate:
			if err := m.LoadConfig(cfg); err != nil {
				log.Printf("Failed to reload config: %v", err)
			}
			return
		case <-m.forceRefresh:
			// External state changed, re-evaluate from first screen
			log.Printf("Force refresh triggered, re-evaluating screens")
			m.mu.Lock()
			m.currentIndex = 0
			m.mu.Unlock()
			return
		case <-ticker.C:
			// Check if screen duration has elapsed
			if time.Since(screenStart) >= screenDuration {
				m.advanceScreen()
				return
			}

			m.renderScreen(ctx, screen)
		}
	}
}

// renderScreen renders a screen to the display
func (m *Manager) renderScreen(ctx context.Context, screen *Screen) {
	// Check if screen changed - need to clear display before uploading new custom chars
	screenChanged := m.lastScreenID != screen.ID()
	if screenChanged {
		// Clear display first to avoid showing garbage when custom chars change
		if err := m.display.Clear(); err != nil {
			log.Printf("Display clear error: %v", err)
		}
		if err := m.display.Refresh(); err != nil {
			log.Printf("Display refresh error: %v", err)
		}

		// Upload custom characters for the new screen
		m.uploadCustomChars(screen)
		m.lastScreenID = screen.ID()
	}

	m.buffer.Clear()
	if err := screen.Render(ctx, m.buffer); err != nil {
		log.Printf("Render error on screen %s: %v", screen.ID(), err)
	}

	// Write buffer to display
	for row := 0; row < m.buffer.Height(); row++ {
		if err := m.display.WriteAt(row, 0, m.buffer.GetRow(row)); err != nil {
			log.Printf("Display write error: %v", err)
		}
	}

	if err := m.display.Refresh(); err != nil {
		log.Printf("Display refresh error: %v", err)
	}
}

// uploadCustomChars uploads custom characters from widgets that need them
func (m *Manager) uploadCustomChars(screen *Screen) {
	customDisplay, ok := m.display.(display.CustomCharDisplay)
	if !ok {
		return // Display doesn't support custom characters
	}

	slot := 0
	for _, w := range screen.Widgets() {
		// Check if widget provides custom characters
		if hc, ok := w.(interface{ GetCustomChars() []display.CustomChar }); ok {
			chars := hc.GetCustomChars()
			if len(chars) == 0 {
				continue
			}

			// Assign slot to widget if it supports it
			if slotSetter, ok := w.(interface{ SetCustomCharSlot(int) }); ok {
				slotSetter.SetCustomCharSlot(slot)
			}

			for _, char := range chars {
				if slot > 7 {
					break // Max 8 custom characters
				}
				if err := customDisplay.SetCustomChar(slot, char); err != nil {
					log.Printf("Failed to set custom char %d: %v", slot, err)
				}
				slot++
			}
		}
	}
}

// advanceScreen moves to the next displayable screen
func (m *Manager) advanceScreen() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.screens) == 0 {
		return
	}

	// Advance to next screen
	m.currentIndex = (m.currentIndex + 1) % len(m.screens)
}

// Stop stops the manager
func (m *Manager) Stop() {
	close(m.stopChan)
}

// CurrentScreen returns the currently displayed screen
func (m *Manager) CurrentScreen() *Screen {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.screens) == 0 || m.currentIndex >= len(m.screens) {
		return nil
	}

	return m.screens[m.currentIndex]
}

// ScreenCount returns the number of loaded screens
func (m *Manager) ScreenCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.screens)
}
