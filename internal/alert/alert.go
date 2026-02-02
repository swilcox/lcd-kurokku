package alert

import (
	"context"
	"encoding/json"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Alert represents an alert message from Redis
type Alert struct {
	Key                string    `json:"-"` // Redis key (not in JSON)
	Timestamp          time.Time `json:"-"` // parsed separately
	Message            string    `json:"message"`
	Priority           int       `json:"priority"`
	DisplayDuration    float64   `json:"display_duration"` // seconds
	DeleteAfterDisplay bool      `json:"delete_after_display"`
}

// alertJSON is used for flexible timestamp parsing
type alertJSON struct {
	Timestamp          string  `json:"timestamp"`
	Message            string  `json:"message"`
	Priority           int     `json:"priority"`
	DisplayDuration    float64 `json:"display_duration"`
	DeleteAfterDisplay bool    `json:"delete_after_display"`
}

// ParseAlert parses JSON alert data
func ParseAlert(key string, data []byte) (*Alert, error) {
	var raw alertJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	alert := &Alert{
		Key:                key,
		Message:            raw.Message,
		Priority:           raw.Priority,
		DisplayDuration:    raw.DisplayDuration,
		DeleteAfterDisplay: raw.DeleteAfterDisplay,
	}

	// Parse timestamp with multiple format attempts
	alert.Timestamp = parseTimestamp(raw.Timestamp)

	return alert, nil
}

// parseTimestamp tries multiple formats to parse a timestamp string
func parseTimestamp(s string) time.Time {
	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t
		}
	}

	// If all parsing fails, return current time
	return time.Now()
}

// Manager watches for alerts via Redis keyspace notifications
type Manager struct {
	client      *redis.Client
	keyPrefix   string
	alerts      map[string]*Alert
	mu          sync.RWMutex
	subscribers []func([]*Alert)
}

// NewManager creates an alert manager
func NewManager(client *redis.Client, keyPrefix string) *Manager {
	return &Manager{
		client:    client,
		keyPrefix: keyPrefix,
		alerts:    make(map[string]*Alert),
	}
}

// OnAlertsChange registers a callback for when alerts change
func (m *Manager) OnAlertsChange(callback func([]*Alert)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subscribers = append(m.subscribers, callback)
}

// GetAlerts returns current alerts sorted by priority (highest first)
func (m *Manager) GetAlerts() []*Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()

	alerts := make([]*Alert, 0, len(m.alerts))
	for _, a := range m.alerts {
		alerts = append(alerts, a)
	}

	// Sort by priority (highest first), then by timestamp (newest first)
	sort.Slice(alerts, func(i, j int) bool {
		if alerts[i].Priority != alerts[j].Priority {
			return alerts[i].Priority > alerts[j].Priority
		}
		return alerts[i].Timestamp.After(alerts[j].Timestamp)
	})

	return alerts
}

// GetHighestPriorityAlert returns the most important alert, or nil
func (m *Manager) GetHighestPriorityAlert() *Alert {
	alerts := m.GetAlerts()
	if len(alerts) == 0 {
		return nil
	}
	return alerts[0]
}

// HasAlerts returns true if there are any active alerts
func (m *Manager) HasAlerts() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.alerts) > 0
}

// LoadExisting loads any existing alert keys from Redis
func (m *Manager) LoadExisting(ctx context.Context) error {
	pattern := m.keyPrefix + "*"
	keys, err := m.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	for _, key := range keys {
		data, err := m.client.Get(ctx, key).Bytes()
		if err != nil {
			log.Printf("Failed to get alert %s: %v", key, err)
			continue
		}

		alert, err := ParseAlert(key, data)
		if err != nil {
			log.Printf("Failed to parse alert %s: %v", key, err)
			continue
		}

		m.mu.Lock()
		m.alerts[key] = alert
		m.mu.Unlock()
	}

	log.Printf("Loaded %d existing alerts", len(keys))
	return nil
}

// Watch starts watching for alert key changes via keyspace notifications
func (m *Manager) Watch(ctx context.Context) error {
	// Enable keyspace notifications (KEA = Keyspace + Keyevent + All standard events)
	if err := m.client.ConfigSet(ctx, "notify-keyspace-events", "KEA").Err(); err != nil {
		log.Printf("Warning: Could not set notify-keyspace-events (may require Redis config permissions): %v", err)
	}

	// Subscribe to keyspace events for our prefix
	// Pattern: __keyspace@0__:kurokku:alert:*
	pattern := "__keyspace@0__:" + m.keyPrefix + "*"

	pubsub := m.client.PSubscribe(ctx, pattern)
	defer pubsub.Close()

	log.Printf("Watching for alerts with pattern: %s", pattern)

	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-ch:
			if msg == nil {
				continue
			}

			// Extract the actual key from the channel name
			// Channel: __keyspace@0__:kurokku:alert:weather:spring_hill:0
			// Key: kurokku:alert:weather:spring_hill:0
			key := strings.TrimPrefix(msg.Channel, "__keyspace@0__:")
			operation := msg.Payload // "set", "del", "expired", etc.

			m.handleKeyEvent(ctx, key, operation)
		}
	}
}

// handleKeyEvent processes a keyspace notification
func (m *Manager) handleKeyEvent(ctx context.Context, key, operation string) {
	switch operation {
	case "set":
		// Key was set or updated - fetch and parse it
		data, err := m.client.Get(ctx, key).Bytes()
		if err != nil {
			log.Printf("Failed to get alert %s: %v", key, err)
			return
		}

		alert, err := ParseAlert(key, data)
		if err != nil {
			log.Printf("Failed to parse alert %s: %v", key, err)
			return
		}

		m.mu.Lock()
		m.alerts[key] = alert
		m.mu.Unlock()

		log.Printf("Alert added/updated: %s (priority=%d)", key, alert.Priority)

	case "del", "expired":
		// Key was deleted or expired
		m.mu.Lock()
		delete(m.alerts, key)
		m.mu.Unlock()

		log.Printf("Alert removed: %s", key)
	}

	// Notify subscribers
	m.notifySubscribers()
}

// RemoveAlert removes an alert and optionally deletes from Redis
func (m *Manager) RemoveAlert(ctx context.Context, key string, deleteFromRedis bool) {
	m.mu.Lock()
	delete(m.alerts, key)
	m.mu.Unlock()

	if deleteFromRedis {
		if err := m.client.Del(ctx, key).Err(); err != nil {
			log.Printf("Failed to delete alert key %s: %v", key, err)
		}
	}

	m.notifySubscribers()
}

// notifySubscribers calls all registered callbacks
func (m *Manager) notifySubscribers() {
	alerts := m.GetAlerts()

	m.mu.RLock()
	subscribers := make([]func([]*Alert), len(m.subscribers))
	copy(subscribers, m.subscribers)
	m.mu.RUnlock()

	for _, cb := range subscribers {
		cb(alerts)
	}
}
