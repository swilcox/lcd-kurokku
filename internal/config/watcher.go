package config

import (
	"context"
	"log"
	"strings"
	"sync"

	"github.com/redis/go-redis/v9"
)

// Watcher monitors Redis for configuration changes
type Watcher struct {
	client        *redis.Client
	configKey     string
	configChannel string
	currentConfig *Config
	callbacks     []func(*Config)
	mu            sync.RWMutex
}

// NewWatcher creates a configuration watcher
func NewWatcher(client *redis.Client, configKey, configChannel string) *Watcher {
	return &Watcher{
		client:        client,
		configKey:     configKey,
		configChannel: configChannel,
	}
}

// OnConfigChange registers a callback for configuration changes
func (w *Watcher) OnConfigChange(callback func(*Config)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.callbacks = append(w.callbacks, callback)
}

// GetConfig returns the current configuration
func (w *Watcher) GetConfig() *Config {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.currentConfig
}

// SetConfig updates the current configuration
func (w *Watcher) SetConfig(cfg *Config) {
	w.mu.Lock()
	w.currentConfig = cfg
	callbacks := make([]func(*Config), len(w.callbacks))
	copy(callbacks, w.callbacks)
	w.mu.Unlock()

	// Notify all callbacks
	for _, cb := range callbacks {
		cb(cfg)
	}
}

// LoadFromRedis attempts to load configuration from Redis
func (w *Watcher) LoadFromRedis(ctx context.Context) (*Config, error) {
	data, err := w.client.Get(ctx, w.configKey).Bytes()
	if err != nil {
		return nil, err
	}

	cfg, err := ParseJSON(data)
	if err != nil {
		return nil, err
	}

	w.SetConfig(cfg)
	return cfg, nil
}

// SaveToRedis saves the current configuration to Redis
func (w *Watcher) SaveToRedis(ctx context.Context, cfg *Config) error {
	data, err := cfg.ToJSON()
	if err != nil {
		return err
	}

	return w.client.Set(ctx, w.configKey, data, 0).Err()
}

// Watch starts watching for configuration changes via both pub/sub and keyspace notifications
func (w *Watcher) Watch(ctx context.Context) error {
	// Enable keyspace notifications (KEA = Keyspace + Keyevent + All standard events)
	if err := w.client.ConfigSet(ctx, "notify-keyspace-events", "KEA").Err(); err != nil {
		log.Printf("Warning: Could not set notify-keyspace-events (may require Redis config permissions): %v", err)
	}

	// Subscribe to both:
	// 1. Explicit pub/sub channel for manual reload signals
	// 2. Keyspace notifications for when the config key changes
	patterns := []string{w.configChannel}

	// Add keyspace notification pattern if we have a config key
	if w.configKey != "" {
		keyspacePattern := "__keyspace@0__:" + w.configKey
		patterns = append(patterns, keyspacePattern)
	}

	pubsub := w.client.PSubscribe(ctx, patterns...)
	defer pubsub.Close()

	log.Printf("Watching config: channel=%s, key=%s", w.configChannel, w.configKey)

	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-ch:
			if msg == nil {
				continue
			}

			shouldReload := false

			// Check if it's a keyspace notification
			if strings.HasPrefix(msg.Channel, "__keyspace@") {
				if msg.Payload == "set" {
					log.Printf("Config key changed via SET")
					shouldReload = true
				}
			} else {
				// It's a pub/sub message
				log.Printf("Config reload signal received: %s", msg.Payload)
				shouldReload = true
			}

			if shouldReload {
				cfg, err := w.LoadFromRedis(ctx)
				if err != nil {
					log.Printf("Failed to reload config: %v", err)
					continue
				}
				log.Printf("Configuration reloaded successfully")
				w.SetConfig(cfg)
			}
		}
	}
}

// PublishReload sends a reload signal via pub/sub
func (w *Watcher) PublishReload(ctx context.Context) error {
	return w.client.Publish(ctx, w.configChannel, "reload").Err()
}
