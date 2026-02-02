package config

import (
	"testing"
)

func TestParseJSON(t *testing.T) {
	jsonData := []byte(`{
		"display": {
			"type": "virtual",
			"width": 20,
			"height": 4
		},
		"redis": {
			"address": "localhost:6379",
			"config_key": "kurokku:config",
			"config_channel": "kurokku:config:updates"
		},
		"screens": [
			{
				"id": "test_screen",
				"duration_ms": 5000,
				"widgets": [
					{
						"type": "clock",
						"row": 0,
						"col": 0,
						"width": 20,
						"config": {
							"format": "15:04:05"
						}
					}
				]
			}
		]
	}`)

	cfg, err := ParseJSON(jsonData)
	if err != nil {
		t.Fatalf("failed to parse config: %v", err)
	}

	if cfg.Display.Type != "virtual" {
		t.Errorf("expected display type 'virtual', got %q", cfg.Display.Type)
	}

	if cfg.Display.Width != 20 {
		t.Errorf("expected width 20, got %d", cfg.Display.Width)
	}

	if cfg.Display.Height != 4 {
		t.Errorf("expected height 4, got %d", cfg.Display.Height)
	}

	if len(cfg.Screens) != 1 {
		t.Errorf("expected 1 screen, got %d", len(cfg.Screens))
	}

	if cfg.Screens[0].ID != "test_screen" {
		t.Errorf("expected screen id 'test_screen', got %q", cfg.Screens[0].ID)
	}

	if cfg.Screens[0].DurationMs != 5000 {
		t.Errorf("expected duration 5000, got %d", cfg.Screens[0].DurationMs)
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				Display: DisplayConfig{Type: "virtual", Width: 20, Height: 4},
				Screens: []ScreenConfig{
					{ID: "test", DurationMs: 1000, Widgets: []WidgetConfig{{Type: "clock"}}},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid display type",
			cfg: &Config{
				Display: DisplayConfig{Type: "invalid", Width: 20, Height: 4},
				Screens: []ScreenConfig{
					{ID: "test", DurationMs: 1000, Widgets: []WidgetConfig{{Type: "clock"}}},
				},
			},
			wantErr: true,
		},
		{
			name: "zero dimensions",
			cfg: &Config{
				Display: DisplayConfig{Type: "virtual", Width: 0, Height: 4},
				Screens: []ScreenConfig{
					{ID: "test", DurationMs: 1000, Widgets: []WidgetConfig{{Type: "clock"}}},
				},
			},
			wantErr: true,
		},
		{
			name: "no screens",
			cfg: &Config{
				Display: DisplayConfig{Type: "virtual", Width: 20, Height: 4},
				Screens: []ScreenConfig{},
			},
			wantErr: true,
		},
		{
			name: "screen without id",
			cfg: &Config{
				Display: DisplayConfig{Type: "virtual", Width: 20, Height: 4},
				Screens: []ScreenConfig{
					{ID: "", DurationMs: 1000, Widgets: []WidgetConfig{{Type: "clock"}}},
				},
			},
			wantErr: true,
		},
		{
			name: "screen without widgets",
			cfg: &Config{
				Display: DisplayConfig{Type: "virtual", Width: 20, Height: 4},
				Screens: []ScreenConfig{
					{ID: "test", DurationMs: 1000, Widgets: []WidgetConfig{}},
				},
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestI2CAddressParsing(t *testing.T) {
	tests := []struct {
		address  string
		expected uint8
		wantErr  bool
	}{
		{"0x27", 0x27, false},
		{"0X27", 0x27, false},
		{"27", 0x27, false},
		{"0x3F", 0x3F, false},
		{"invalid", 0, true},
	}

	for _, tc := range tests {
		cfg := I2CConfig{Address: tc.address}
		result, err := cfg.GetAddressUint8()

		if (err != nil) != tc.wantErr {
			t.Errorf("GetAddressUint8(%q) error = %v, wantErr %v", tc.address, err, tc.wantErr)
		}

		if !tc.wantErr && result != tc.expected {
			t.Errorf("GetAddressUint8(%q) = %d, want %d", tc.address, result, tc.expected)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if err := cfg.Validate(); err != nil {
		t.Errorf("DefaultConfig validation failed: %v", err)
	}

	if cfg.Display.Type != "virtual" {
		t.Errorf("expected virtual display, got %q", cfg.Display.Type)
	}
}
