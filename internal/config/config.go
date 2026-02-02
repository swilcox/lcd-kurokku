package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config represents the full application configuration
type Config struct {
	Display DisplayConfig `json:"display"`
	Redis   RedisConfig   `json:"redis"`
	Screens []ScreenConfig `json:"screens"`
}

// DisplayConfig configures the LCD display
type DisplayConfig struct {
	Type   string    `json:"type"` // "lcd" or "virtual"
	Width  int       `json:"width"`
	Height int       `json:"height"`
	I2C    I2CConfig `json:"i2c,omitempty"`
}

// I2CConfig contains I2C bus settings
type I2CConfig struct {
	Bus     int    `json:"bus"`
	Address string `json:"address"` // hex string like "0x27"
}

// GetAddressUint8 parses the hex address string to uint8
func (c I2CConfig) GetAddressUint8() (uint8, error) {
	addr := strings.TrimPrefix(c.Address, "0x")
	addr = strings.TrimPrefix(addr, "0X")
	val, err := strconv.ParseUint(addr, 16, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid I2C address %q: %w", c.Address, err)
	}
	return uint8(val), nil
}

// RedisConfig configures Redis connection
type RedisConfig struct {
	Address       string `json:"address"`
	Password      string `json:"password,omitempty"`
	DB            int    `json:"db,omitempty"`
	ConfigKey     string `json:"config_key"`
	ConfigChannel string `json:"config_channel"`
	AlertPrefix   string `json:"alert_prefix,omitempty"` // e.g., "kurokku:alert:"
}

// ScreenConfig defines a display screen
type ScreenConfig struct {
	ID         string           `json:"id"`
	DurationMs int              `json:"duration_ms"`
	Condition  *ConditionConfig `json:"condition,omitempty"`
	Cron       string           `json:"cron,omitempty"` // Cron expression for when screen is active
	Widgets    []WidgetConfig   `json:"widgets"`
}

// ConditionConfig defines when a screen should be displayed
type ConditionConfig struct {
	Type       string            `json:"type"` // redis_key_exists, redis_value, all, any, not
	Key        string            `json:"key,omitempty"`
	Op         string            `json:"op,omitempty"`  // eq, ne, gt, lt, contains
	Value      string            `json:"value,omitempty"`
	Conditions []ConditionConfig `json:"conditions,omitempty"` // for all/any
	Condition  *ConditionConfig  `json:"condition,omitempty"`  // for not
}

// WidgetConfig defines a widget placement and configuration
type WidgetConfig struct {
	Type   string                 `json:"type"`
	Row    int                    `json:"row"`
	Col    int                    `json:"col"`
	Width  int                    `json:"width"`
	Height int                    `json:"height,omitempty"`
	Config map[string]interface{} `json:"config,omitempty"`
}

// LoadFromFile loads configuration from a JSON file
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	return ParseJSON(data)
}

// ParseJSON parses configuration from JSON bytes
func ParseJSON(data []byte) (*Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

// Validate checks the configuration for errors
func (c *Config) Validate() error {
	if c.Display.Width <= 0 || c.Display.Height <= 0 {
		return fmt.Errorf("display dimensions must be positive")
	}

	if c.Display.Type != "lcd" && c.Display.Type != "virtual" {
		return fmt.Errorf("display type must be 'lcd' or 'virtual'")
	}

	if len(c.Screens) == 0 {
		return fmt.Errorf("at least one screen is required")
	}

	for i, screen := range c.Screens {
		if screen.ID == "" {
			return fmt.Errorf("screen %d: id is required", i)
		}
		if screen.DurationMs <= 0 {
			return fmt.Errorf("screen %s: duration_ms must be positive", screen.ID)
		}
		if len(screen.Widgets) == 0 {
			return fmt.Errorf("screen %s: at least one widget is required", screen.ID)
		}
	}

	return nil
}

// DefaultConfig returns a default configuration for development
func DefaultConfig() *Config {
	return &Config{
		Display: DisplayConfig{
			Type:   "virtual",
			Width:  20,
			Height: 4,
		},
		Redis: RedisConfig{
			Address:       "localhost:6379",
			ConfigKey:     "kurokku:config",
			ConfigChannel: "kurokku:config:updates",
		},
		Screens: []ScreenConfig{
			{
				ID:         "clock",
				DurationMs: 5000,
				Widgets: []WidgetConfig{
					{
						Type:   "clock",
						Row:    0,
						Col:    0,
						Width:  20,
						Height: 1,
						Config: map[string]interface{}{
							"format":   "15:04:05",
							"timezone": "Local",
						},
					},
					{
						Type:   "clock",
						Row:    1,
						Col:    0,
						Width:  20,
						Height: 1,
						Config: map[string]interface{}{
							"format":   "Mon Jan 2, 2006",
							"timezone": "Local",
						},
					},
				},
			},
		},
	}
}

// ToJSON serializes the config to JSON
func (c *Config) ToJSON() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}
