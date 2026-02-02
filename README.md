# LCD-Kurokku

A configurable LCD display driver for Raspberry Pi with Redis integration. Displays clocks, text from Redis keys, and supports conditional screens (e.g., weather alerts).

## Features

- **Multiple display backends**: Real HD44780 LCD via I2C, or virtual terminal display for development
- **Widget system**: Clock (with timezone support), static text, Redis-sourced text
- **Screen cycling**: Multiple screens rotate based on configurable duration
- **Conditional screens**: Show screens only when Redis keys exist or match values
- **Live config reload**: Update configuration via Redis pub/sub without restart
- **Cross-compilation**: Single binary deploys to Raspberry Pi

## Quick Start

```bash
# Run with virtual display (development)
make run

# Build for Raspberry Pi
make build-pi

# Deploy to Pi
PI_HOST=pi@192.168.1.100 make deploy
```

## Configuration

Configuration is loaded from (in order):
1. Redis key `kurokku:config`
2. Local `config.json` file
3. Built-in default

### Example config.json

```json
{
  "display": {
    "type": "virtual",
    "width": 20,
    "height": 4,
    "i2c": { "bus": 1, "address": "0x27" }
  },
  "redis": {
    "address": "localhost:6379",
    "config_key": "kurokku:config",
    "config_channel": "kurokku:config:updates"
  },
  "screens": [
    {
      "id": "clock",
      "duration_ms": 5000,
      "widgets": [
        {
          "type": "clock",
          "row": 0, "col": 0, "width": 20,
          "config": { "format": "15:04:05", "timezone": "Local", "center": true }
        }
      ]
    }
  ]
}
```

## Widgets

### clock

Displays current time with timezone support.

```json
{
  "type": "clock",
  "row": 0, "col": 0, "width": 20,
  "config": {
    "format": "15:04:05",
    "timezone": "America/New_York",
    "center": true
  }
}
```

Format uses Go time format (reference time: `Mon Jan 2 15:04:05 MST 2006`).

### static_text

Displays fixed text.

```json
{
  "type": "static_text",
  "row": 0, "col": 0, "width": 20,
  "config": { "text": "Hello World", "center": true }
}
```

### redis_text

Displays text from a Redis key.

```json
{
  "type": "redis_text",
  "row": 0, "col": 0, "width": 20, "height": 2,
  "config": {
    "key": "myapp:message",
    "default": "No data",
    "refresh_ms": 1000
  }
}
```

### alert

Displays the highest priority alert from the alert system.

```json
{
  "type": "alert",
  "row": 0, "col": 0, "width": 20, "height": 4,
  "config": {
    "show_header": true,
    "header_text": "** ALERT **"
  }
}
```

## Alert System

Alerts are JSON objects stored in Redis under a configurable prefix (default: `kurokku:alert:`). The system uses Redis keyspace notifications to react to alerts in real-time.

### Alert JSON Format

```json
{
  "timestamp": "2026-01-31T15:53:24.158492",
  "message": "Cold Weather Advisory",
  "priority": 1,
  "display_duration": 9.3,
  "delete_after_display": false
}
```

| Field | Description |
|-------|-------------|
| `timestamp` | ISO 8601 timestamp |
| `message` | Alert text to display |
| `priority` | Higher number = higher priority |
| `display_duration` | How long to show (seconds) |
| `delete_after_display` | Remove from Redis after showing |

### Setting Alerts

```bash
# Set an alert
redis-cli SET "kurokku:alert:weather:spring_hill:0" '{"timestamp":"2026-01-31T15:53:24.158492","message":"Cold Weather Advisory","priority":1,"display_duration":9.3,"delete_after_display":false}'

# Remove an alert
redis-cli DEL "kurokku:alert:weather:spring_hill:0"
```

### Redis Keyspace Notifications

The app automatically enables keyspace notifications (`notify-keyspace-events KEA`) on startup. If your Redis instance doesn't allow runtime config changes, add to `redis.conf`:

```
notify-keyspace-events KEA
```

## Conditional Screens

Screens can include conditions to control when they appear:

```json
{
  "id": "weather_alert",
  "duration_ms": 10000,
  "condition": {
    "type": "redis_key_exists",
    "key": "weather:alert:active"
  },
  "widgets": [...]
}
```

### Condition Types

| Type | Description |
|------|-------------|
| `redis_key_exists` | True if key exists |
| `redis_value` | Compare key value (ops: `eq`, `ne`, `gt`, `lt`, `gte`, `lte`, `contains`) |
| `has_alerts` | True if there are any active alerts |
| `all` | AND multiple conditions |
| `any` | OR multiple conditions |
| `not` | Invert a condition |

### Examples

```json
{"type": "redis_key_exists", "key": "alert:active"}

{"type": "redis_value", "key": "temperature", "op": "gt", "value": "100"}

{"type": "all", "conditions": [
  {"type": "redis_key_exists", "key": "feature:enabled"},
  {"type": "redis_value", "key": "status", "op": "eq", "value": "ready"}
]}

{"type": "not", "condition": {"type": "redis_key_exists", "key": "maintenance"}}
```

## Live Configuration Reload

To reload configuration without restarting:

```bash
# Update config in Redis
redis-cli SET kurokku:config "$(cat config.json)"

# Trigger reload
redis-cli PUBLISH kurokku:config:updates reload
```

## Hardware Setup

### Raspberry Pi Wiring (I2C)

| LCD Pin | Pi Pin |
|---------|--------|
| GND | GND |
| VCC | 5V |
| SDA | GPIO 2 (SDA) |
| SCL | GPIO 3 (SCL) |

Enable I2C on the Pi:

```bash
sudo raspi-config  # Interface Options -> I2C -> Enable
```

Find your LCD's I2C address:

```bash
i2cdetect -y 1  # Usually 0x27 or 0x3F
```

### Running on Pi

```bash
# Set display type to lcd in config.json
{
  "display": {
    "type": "lcd",
    "width": 20,
    "height": 4,
    "i2c": { "bus": 1, "address": "0x27" }
  }
}

# Run
./kurokku -config config.json
```

## Development

```bash
# Run tests
make test

# Format code
make fmt

# Build all targets
make build      # Local
make build-pi   # ARM 32-bit
make build-pi64 # ARM 64-bit
```

## License

MIT
