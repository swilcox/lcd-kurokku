# LCD-Kurokku

A configurable LCD display driver for Raspberry Pi with Redis integration. Displays clocks, system metrics, text from Redis keys, and supports conditional screens.

## Features

- **Multiple display backends**: Real HD44780 LCD via I2C, or virtual terminal display for development
- **Widget system**: Clock, system stats, bar graphs, animations, icons, and more
- **Screen cycling**: Multiple screens rotate based on configurable duration
- **Conditional screens**: Show screens only when Redis keys exist or match values
- **Alert system**: Real-time alerts via Redis keyspace notifications
- **Live config reload**: Update configuration via Redis pub/sub without restart
- **Cross-compilation**: Single binary deploys to Raspberry Pi

## Quick Start

```bash
# Run with virtual display (development)
go run ./cmd/kurokku -virtual

# Build for Raspberry Pi
GOOS=linux GOARCH=arm GOARM=7 go build -o build/kurokku-pi ./cmd/kurokku

# Run with config file
./kurokku -config config.json
```

When using virtual display, logs are written to `/tmp/kurokku.log` to avoid interfering with the terminal UI.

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
    "config_channel": "kurokku:config:updates",
    "alert_prefix": "kurokku:alert:"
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

### Display Configuration

| Field | Description |
|-------|-------------|
| `type` | `"lcd"` for hardware LCD, `"virtual"` for terminal display |
| `width` | Display width in characters (typically 16 or 20) |
| `height` | Display height in rows (typically 2 or 4) |
| `i2c.bus` | I2C bus number (usually 1 on Raspberry Pi) |
| `i2c.address` | I2C address as hex string (e.g., `"0x27"` or `"0x3F"`) |

### Redis Configuration

| Field | Description |
|-------|-------------|
| `address` | Redis server address (e.g., `"localhost:6379"`) |
| `password` | Redis password (optional) |
| `db` | Redis database number (optional, default 0) |
| `config_key` | Key for storing configuration in Redis |
| `config_channel` | Pub/sub channel for config reload notifications |
| `alert_prefix` | Prefix for alert keys (default: `"kurokku:alert:"`) |

## Screens

Screens define what is displayed and when. The display cycles through screens based on their duration.

### Screen Configuration

| Field | Description |
|-------|-------------|
| `id` | Unique screen identifier |
| `duration_ms` | How long to display the screen (milliseconds) |
| `condition` | Optional condition that must be true for screen to display |
| `cron` | Optional cron expression for time-based display |
| `widgets` | Array of widgets to display on this screen |

### Example Screen

```json
{
  "id": "system_stats",
  "duration_ms": 10000,
  "condition": {
    "type": "redis_key_exists",
    "key": "show_stats"
  },
  "widgets": [
    { "type": "system_stat", "row": 0, "col": 0, "width": 10, "config": { "stat": "cpu" } },
    { "type": "bar", "row": 0, "col": 10, "width": 10, "config": { "source": "system_cpu" } }
  ]
}
```

## Widgets

All widgets share common placement properties:

| Field | Description |
|-------|-------------|
| `type` | Widget type name |
| `row` | Starting row (0-indexed) |
| `col` | Starting column (0-indexed) |
| `width` | Widget width in characters |
| `height` | Widget height in rows (optional, default 1) |
| `config` | Widget-specific configuration |

---

### clock

Displays current time with timezone support.

| Config | Description | Default |
|--------|-------------|---------|
| `format` | Go time format string | `"15:04:05"` |
| `timezone` | Timezone name (e.g., `"America/New_York"`) | `"Local"` |
| `center` | Center text in width | `false` |

Format uses Go time format (reference time: `Mon Jan 2 15:04:05 MST 2006`).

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

---

### static_text

Displays fixed text.

| Config | Description | Default |
|--------|-------------|---------|
| `text` | Text to display | `""` |
| `center` | Center text in width | `false` |

```json
{
  "type": "static_text",
  "row": 0, "col": 0, "width": 20,
  "config": { "text": "Hello World", "center": true }
}
```

---

### redis_text

Displays text from a Redis key.

| Config | Description | Default |
|--------|-------------|---------|
| `key` | Redis key to read | `""` |
| `default` | Text to show if key doesn't exist | `""` |
| `center` | Center text in width | `false` |
| `word_wrap` | Wrap text at word boundaries (multi-line) | `false` |
| `refresh_ms` | Refresh interval in milliseconds | `1000` |

```json
{
  "type": "redis_text",
  "row": 0, "col": 0, "width": 20, "height": 2,
  "config": {
    "key": "myapp:message",
    "default": "No data",
    "word_wrap": true,
    "refresh_ms": 1000
  }
}
```

---

### system_stat

Displays system metrics (CPU, memory, disk) as text.

| Config | Description | Default |
|--------|-------------|---------|
| `stat` | Metric type: `"cpu"`, `"memory"`, or `"disk"` | `"cpu"` |
| `mount` | Mount path for disk stat | `"/"` |
| `label` | Show label (e.g., "CPU:") | `true` |
| `center` | Center text in width | `false` |

Default refresh intervals: CPU 2s, Memory 5s, Disk 30s.

```json
{
  "type": "system_stat",
  "row": 0, "col": 0, "width": 10,
  "config": { "stat": "cpu", "label": true }
}
```

Output example: `CPU: 45%`

---

### bar

Displays a horizontal bar graph from various data sources.

| Config | Description | Default |
|--------|-------------|---------|
| `source` | Data source (see below) | `"system_cpu"` |
| `source_config` | Source-specific config | `{}` |
| `min` | Minimum value | `0` |
| `max` | Maximum value | `100` |
| `show_value` | Show percentage value after bar | `false` |
| `style` | Bar style: `"blocks"`, `"ascii"`, `"simple"` | `"blocks"` |

**Data Sources:**

| Source | Description | source_config |
|--------|-------------|---------------|
| `system_cpu` | CPU usage percentage | - |
| `system_memory` | Memory usage percentage | - |
| `system_disk` | Disk usage percentage | `mount`: mount path (default `"/"`) |
| `redis` | Value from Redis key | `key`: Redis key name |

**Bar Styles:**

- `blocks` - Uses custom LCD characters with bordered empty/half blocks and solid fill
- `ascii` - ASCII style: `[=====>----]`
- `simple` - Simple hash marks: `#####     `

```json
{
  "type": "bar",
  "row": 1, "col": 0, "width": 20,
  "config": {
    "source": "system_cpu",
    "style": "blocks",
    "show_value": true
  }
}
```

```json
{
  "type": "bar",
  "row": 2, "col": 0, "width": 20,
  "config": {
    "source": "redis",
    "source_config": { "key": "sensors:temperature" },
    "min": 0,
    "max": 50
  }
}
```

---

### icon

Displays a custom 5x8 pixel character.

| Config | Description | Default |
|--------|-------------|---------|
| `icon` | Icon name (see below) | `""` |

**Available Icons:**

- `heart` - Heart shape
- `thermometer` - Thermometer
- `droplet` / `water` - Water droplet
- `sun` - Sun
- `moon` - Crescent moon
- `bell` / `alert` - Bell/notification
- `check` - Checkmark
- `cross` / `x` - X mark

```json
{
  "type": "icon",
  "row": 0, "col": 0, "width": 1,
  "config": { "icon": "thermometer" }
}
```

Note: HD44780 displays support up to 8 custom characters total across all widgets.

---

### animation

Displays procedural animations.

| Config | Description | Default |
|--------|-------------|---------|
| `animation` | Animation type (see below) | `"matrix"` |
| `speed_ms` | Frame interval in milliseconds | `100` |

**Animation Types:**

| Type | Description |
|------|-------------|
| `matrix` | Falling characters (Matrix-style) |
| `snow` | Falling snowflakes |
| `rain` | Falling rain drops |
| `snake` | Snake moving around the area |
| `sparkle` | Random sparkling characters |
| `pong` | Bouncing ball with paddles |

```json
{
  "type": "animation",
  "row": 0, "col": 0, "width": 20, "height": 4,
  "config": { "animation": "matrix", "speed_ms": 150 }
}
```

---

### alert

Displays the highest priority alert from the alert system.

| Config | Description | Default |
|--------|-------------|---------|
| `show_header` | Show header line | `true` |
| `header_text` | Header text | `"** ALERT **"` |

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
redis-cli SET "kurokku:alert:weather:advisory" '{"timestamp":"2026-01-31T15:53:24.158492","message":"Cold Weather Advisory","priority":1,"display_duration":9.3,"delete_after_display":false}'

# Remove an alert
redis-cli DEL "kurokku:alert:weather:advisory"
```

### Redis Keyspace Notifications

The app automatically enables keyspace notifications (`notify-keyspace-events KEA`) on startup. If your Redis instance doesn't allow runtime config changes, add to `redis.conf`:

```
notify-keyspace-events KEA
```

## Conditional Screens

Screens can include conditions to control when they appear.

### Condition Types

| Type | Description |
|------|-------------|
| `redis_key_exists` | True if key exists |
| `redis_value` | Compare key value |
| `has_alerts` | True if there are any active alerts |
| `all` | AND multiple conditions |
| `any` | OR multiple conditions |
| `not` | Invert a condition |

### redis_key_exists

```json
{
  "type": "redis_key_exists",
  "key": "feature:enabled"
}
```

### redis_value

| Field | Description |
|-------|-------------|
| `key` | Redis key to check |
| `op` | Comparison operator: `eq`, `ne`, `gt`, `lt`, `gte`, `lte`, `contains` |
| `value` | Value to compare against |

```json
{
  "type": "redis_value",
  "key": "temperature",
  "op": "gt",
  "value": "100"
}
```

### has_alerts

```json
{
  "type": "has_alerts"
}
```

### all (AND)

```json
{
  "type": "all",
  "conditions": [
    { "type": "redis_key_exists", "key": "feature:enabled" },
    { "type": "redis_value", "key": "status", "op": "eq", "value": "ready" }
  ]
}
```

### any (OR)

```json
{
  "type": "any",
  "conditions": [
    { "type": "has_alerts" },
    { "type": "redis_key_exists", "key": "urgent_message" }
  ]
}
```

### not

```json
{
  "type": "not",
  "condition": { "type": "redis_key_exists", "key": "maintenance_mode" }
}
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

## Example Configurations

### System Monitor (16x2)

```json
{
  "display": { "type": "virtual", "width": 16, "height": 2 },
  "screens": [
    {
      "id": "cpu",
      "duration_ms": 5000,
      "widgets": [
        { "type": "system_stat", "row": 0, "col": 0, "width": 16, "config": { "stat": "cpu", "center": true } },
        { "type": "bar", "row": 1, "col": 0, "width": 16, "config": { "source": "system_cpu", "style": "blocks" } }
      ]
    },
    {
      "id": "memory",
      "duration_ms": 5000,
      "widgets": [
        { "type": "system_stat", "row": 0, "col": 0, "width": 16, "config": { "stat": "memory", "center": true } },
        { "type": "bar", "row": 1, "col": 0, "width": 16, "config": { "source": "system_memory", "style": "blocks" } }
      ]
    }
  ]
}
```

### Clock with Weather Alerts (20x4)

```json
{
  "display": { "type": "virtual", "width": 20, "height": 4 },
  "screens": [
    {
      "id": "alert_screen",
      "duration_ms": 10000,
      "condition": { "type": "has_alerts" },
      "widgets": [
        { "type": "alert", "row": 0, "col": 0, "width": 20, "height": 4 }
      ]
    },
    {
      "id": "clock",
      "duration_ms": 5000,
      "widgets": [
        { "type": "clock", "row": 0, "col": 0, "width": 20, "config": { "format": "15:04:05", "center": true } },
        { "type": "clock", "row": 1, "col": 0, "width": 20, "config": { "format": "Mon Jan 2, 2006", "center": true } },
        { "type": "system_stat", "row": 3, "col": 0, "width": 10, "config": { "stat": "cpu" } },
        { "type": "system_stat", "row": 3, "col": 10, "width": 10, "config": { "stat": "memory" } }
      ]
    }
  ]
}
```

## Development

```bash
# Run tests
go test ./...

# Build local
go build -o build/kurokku ./cmd/kurokku

# Build for Raspberry Pi (32-bit)
GOOS=linux GOARCH=arm GOARM=7 go build -o build/kurokku-pi ./cmd/kurokku

# Build for Raspberry Pi (64-bit)
GOOS=linux GOARCH=arm64 go build -o build/kurokku-pi64 ./cmd/kurokku
```

## License

MIT
