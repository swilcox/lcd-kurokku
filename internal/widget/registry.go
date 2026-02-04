package widget

import (
	"fmt"
	"sync"

	"github.com/steven/lcd-kurokku/internal/alert"
	"github.com/steven/lcd-kurokku/internal/config"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// Factory is a function that creates a widget instance
type Factory func(id string, cfg config.WidgetConfig, redis *redisclient.Client) (Widget, error)

// Registry manages widget type registration and creation
type Registry struct {
	factories    map[string]Factory
	redis        *redisclient.Client
	alertManager *alert.Manager
	mu           sync.RWMutex
}

// NewRegistry creates a new widget registry
func NewRegistry(redis *redisclient.Client) *Registry {
	r := &Registry{
		factories: make(map[string]Factory),
		redis:     redis,
	}

	// Register built-in widget types
	r.Register("clock", NewClockWidget)
	r.Register("static_text", NewStaticTextWidget)
	r.Register("redis_text", NewRedisTextWidget)
	r.Register("alert", NewAlertWidget)
	r.Register("animation", NewAnimationWidget)
	r.Register("icon", NewIconWidget)
	r.Register("system_stat", NewSystemStatWidget)
	r.Register("bar", NewBarWidget)

	return r
}

// SetAlertManager sets the alert manager for alert widgets
func (r *Registry) SetAlertManager(mgr *alert.Manager) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.alertManager = mgr
}

// Register adds a widget factory to the registry
func (r *Registry) Register(widgetType string, factory Factory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[widgetType] = factory
}

// Create instantiates a widget from configuration
func (r *Registry) Create(cfg config.WidgetConfig) (Widget, error) {
	r.mu.RLock()
	factory, ok := r.factories[cfg.Type]
	alertMgr := r.alertManager
	r.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("unknown widget type: %s", cfg.Type)
	}

	// Generate a unique ID for the widget
	id := fmt.Sprintf("%s_%d_%d", cfg.Type, cfg.Row, cfg.Col)

	widget, err := factory(id, cfg, r.redis)
	if err != nil {
		return nil, err
	}

	// Inject alert manager for alert widgets
	if alertWidget, ok := widget.(*AlertWidget); ok && alertMgr != nil {
		alertWidget.SetAlertManager(alertMgr)
	}

	return widget, nil
}

// CreateAll creates widgets from a list of configurations
func (r *Registry) CreateAll(configs []config.WidgetConfig) ([]Widget, error) {
	widgets := make([]Widget, 0, len(configs))

	for _, cfg := range configs {
		w, err := r.Create(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create widget at row %d, col %d: %w", cfg.Row, cfg.Col, err)
		}
		widgets = append(widgets, w)
	}

	return widgets, nil
}

// ListTypes returns all registered widget types
func (r *Registry) ListTypes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	types := make([]string, 0, len(r.factories))
	for t := range r.factories {
		types = append(types, t)
	}
	return types
}
