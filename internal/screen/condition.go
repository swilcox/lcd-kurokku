package screen

import (
	"context"
	"log"
	"strconv"
	"strings"

	"github.com/steven/lcd-kurokku/internal/alert"
	"github.com/steven/lcd-kurokku/internal/config"
	redisclient "github.com/steven/lcd-kurokku/internal/redis"
)

// Condition determines if a screen should be displayed
type Condition interface {
	Evaluate(ctx context.Context) bool
}

// ConditionFactory creates conditions from configuration
type ConditionFactory struct {
	redis        *redisclient.Client
	alertManager *alert.Manager
}

// NewConditionFactory creates a condition factory
func NewConditionFactory(redis *redisclient.Client) *ConditionFactory {
	return &ConditionFactory{redis: redis}
}

// SetAlertManager sets the alert manager for alert conditions
func (f *ConditionFactory) SetAlertManager(mgr *alert.Manager) {
	f.alertManager = mgr
}

// Create builds a condition from configuration
func (f *ConditionFactory) Create(cfg *config.ConditionConfig) Condition {
	if cfg == nil {
		return nil
	}

	switch cfg.Type {
	case "redis_key_exists":
		return &RedisKeyExistsCondition{
			redis: f.redis,
			key:   cfg.Key,
		}

	case "redis_value":
		return &RedisValueCondition{
			redis: f.redis,
			key:   cfg.Key,
			op:    cfg.Op,
			value: cfg.Value,
		}

	case "has_alerts":
		log.Printf("Creating has_alerts condition, alertManager=%v", f.alertManager != nil)
		return &HasAlertsCondition{
			alertManager: f.alertManager,
		}

	case "all":
		conditions := make([]Condition, 0, len(cfg.Conditions))
		for i := range cfg.Conditions {
			conditions = append(conditions, f.Create(&cfg.Conditions[i]))
		}
		return &AllCondition{conditions: conditions}

	case "any":
		conditions := make([]Condition, 0, len(cfg.Conditions))
		for i := range cfg.Conditions {
			conditions = append(conditions, f.Create(&cfg.Conditions[i]))
		}
		return &AnyCondition{conditions: conditions}

	case "not":
		return &NotCondition{condition: f.Create(cfg.Condition)}

	default:
		return nil
	}
}

// RedisKeyExistsCondition checks if a Redis key exists
type RedisKeyExistsCondition struct {
	redis *redisclient.Client
	key   string
}

// Evaluate checks if the key exists
func (c *RedisKeyExistsCondition) Evaluate(ctx context.Context) bool {
	if c.redis == nil {
		return false
	}
	exists, err := c.redis.Exists(ctx, c.key)
	return err == nil && exists
}

// RedisValueCondition compares a Redis key's value
type RedisValueCondition struct {
	redis *redisclient.Client
	key   string
	op    string
	value string
}

// Evaluate compares the key's value
func (c *RedisValueCondition) Evaluate(ctx context.Context) bool {
	if c.redis == nil {
		return false
	}

	val, err := c.redis.Get(ctx, c.key)
	if err != nil {
		return false
	}

	switch c.op {
	case "eq":
		return val == c.value

	case "ne":
		return val != c.value

	case "contains":
		return strings.Contains(val, c.value)

	case "gt":
		valNum, err1 := strconv.ParseFloat(val, 64)
		targetNum, err2 := strconv.ParseFloat(c.value, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		return valNum > targetNum

	case "lt":
		valNum, err1 := strconv.ParseFloat(val, 64)
		targetNum, err2 := strconv.ParseFloat(c.value, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		return valNum < targetNum

	case "gte":
		valNum, err1 := strconv.ParseFloat(val, 64)
		targetNum, err2 := strconv.ParseFloat(c.value, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		return valNum >= targetNum

	case "lte":
		valNum, err1 := strconv.ParseFloat(val, 64)
		targetNum, err2 := strconv.ParseFloat(c.value, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		return valNum <= targetNum

	default:
		return false
	}
}

// AllCondition requires all sub-conditions to be true (AND)
type AllCondition struct {
	conditions []Condition
}

// Evaluate returns true only if all conditions are true
func (c *AllCondition) Evaluate(ctx context.Context) bool {
	for _, cond := range c.conditions {
		if cond != nil && !cond.Evaluate(ctx) {
			return false
		}
	}
	return true
}

// AnyCondition requires at least one sub-condition to be true (OR)
type AnyCondition struct {
	conditions []Condition
}

// Evaluate returns true if any condition is true
func (c *AnyCondition) Evaluate(ctx context.Context) bool {
	for _, cond := range c.conditions {
		if cond != nil && cond.Evaluate(ctx) {
			return true
		}
	}
	return false
}

// NotCondition inverts a condition
type NotCondition struct {
	condition Condition
}

// Evaluate returns the inverse of the wrapped condition
func (c *NotCondition) Evaluate(ctx context.Context) bool {
	if c.condition == nil {
		return true
	}
	return !c.condition.Evaluate(ctx)
}

// HasAlertsCondition checks if there are any active alerts
type HasAlertsCondition struct {
	alertManager *alert.Manager
}

// Evaluate returns true if there are active alerts
func (c *HasAlertsCondition) Evaluate(ctx context.Context) bool {
	if c.alertManager == nil {
		log.Printf("HasAlertsCondition: alertManager is nil")
		return false
	}
	hasAlerts := c.alertManager.HasAlerts()
	log.Printf("HasAlertsCondition: hasAlerts=%v", hasAlerts)
	return hasAlerts
}
