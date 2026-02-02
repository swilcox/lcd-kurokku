# Claude Code Context

## Project Overview

LCD-Kurokku is a Go application that drives HD44780 LCD displays (typically 20x4 or 16x2) connected via I2C on Raspberry Pi. It includes a virtual terminal display for development on non-Pi machines.

## Architecture

```
cmd/kurokku/main.go     - Entry point, flag parsing, orchestration
internal/
  alert/                - Alert system with Redis keyspace notifications
  config/               - JSON config loading, validation, Redis pub/sub watcher
  display/              - Display interface with LCD (Linux) and virtual (tcell) implementations
  redis/                - Redis client wrapper
  screen/               - Screen management, cycling, conditional display logic
  widget/               - Widget interface and implementations (clock, static_text, redis_text, alert)
```

## Key Design Decisions

- **Build tags**: `lcd.go` uses `//go:build linux` since I2C libraries require Linux. `lcd_stub.go` provides a stub for other platforms.
- **Config fallback**: Redis → local JSON file → built-in default
- **Widget registry**: Factory pattern for creating widgets by type name
- **Conditions**: Screens can have conditions (redis_key_exists, redis_value, all, any, not) that determine if they should display

## Common Tasks

### Adding a new widget type

1. Create `internal/widget/mywidget.go`
2. Implement the `Widget` interface
3. Register in `internal/widget/registry.go` NewRegistry()

### Adding a new condition type

1. Add case in `internal/screen/condition.go` ConditionFactory.Create()
2. Implement the `Condition` interface

## Build Commands

```bash
go build -o build/kurokku ./cmd/kurokku          # Local build
GOOS=linux GOARCH=arm GOARM=7 go build -o build/kurokku-pi ./cmd/kurokku  # Pi build
go test ./...                                      # Run tests
```

## Testing Virtual Display

```bash
go run ./cmd/kurokku -virtual
```

## Dependencies

- `github.com/gdamore/tcell/v2` - Terminal UI for virtual display
- `github.com/redis/go-redis/v9` - Redis client
- `github.com/d2r2/go-hd44780` - HD44780 LCD driver (Linux only)
- `github.com/d2r2/go-i2c` - I2C interface (Linux only)
