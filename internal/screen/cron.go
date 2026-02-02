package screen

import (
	"strconv"
	"strings"
	"time"
)

// CronSchedule represents a parsed cron expression
type CronSchedule struct {
	minutes    []int // 0-59
	hours      []int // 0-23
	daysOfMonth []int // 1-31
	months     []int // 1-12
	daysOfWeek []int // 0-6 (0 = Sunday)
	raw        string
}

// ParseCron parses a cron expression (minute hour day month weekday)
// Supports: *, */n, n, n-m, n,m,o
func ParseCron(expr string) (*CronSchedule, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, nil
	}

	parts := strings.Fields(expr)
	if len(parts) != 5 {
		// Try to be lenient - if fewer parts, assume * for missing ones
		for len(parts) < 5 {
			parts = append(parts, "*")
		}
	}

	schedule := &CronSchedule{raw: expr}

	var err error
	schedule.minutes, err = parseField(parts[0], 0, 59)
	if err != nil {
		return nil, err
	}

	schedule.hours, err = parseField(parts[1], 0, 23)
	if err != nil {
		return nil, err
	}

	schedule.daysOfMonth, err = parseField(parts[2], 1, 31)
	if err != nil {
		return nil, err
	}

	schedule.months, err = parseField(parts[3], 1, 12)
	if err != nil {
		return nil, err
	}

	schedule.daysOfWeek, err = parseField(parts[4], 0, 6)
	if err != nil {
		return nil, err
	}

	return schedule, nil
}

// parseField parses a single cron field
func parseField(field string, min, max int) ([]int, error) {
	field = strings.TrimSpace(field)

	// Handle *
	if field == "*" {
		return makeRange(min, max), nil
	}

	// Handle */n (step)
	if strings.HasPrefix(field, "*/") {
		step, err := strconv.Atoi(field[2:])
		if err != nil || step <= 0 {
			return makeRange(min, max), nil
		}
		var values []int
		for i := min; i <= max; i += step {
			values = append(values, i)
		}
		return values, nil
	}

	// Handle comma-separated values
	if strings.Contains(field, ",") {
		var values []int
		for _, part := range strings.Split(field, ",") {
			partValues, err := parseField(part, min, max)
			if err != nil {
				continue
			}
			values = append(values, partValues...)
		}
		return unique(values), nil
	}

	// Handle range n-m
	if strings.Contains(field, "-") {
		parts := strings.SplitN(field, "-", 2)
		start, err1 := strconv.Atoi(parts[0])
		end, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return makeRange(min, max), nil
		}
		if start < min {
			start = min
		}
		if end > max {
			end = max
		}
		return makeRange(start, end), nil
	}

	// Handle single value
	val, err := strconv.Atoi(field)
	if err != nil {
		return makeRange(min, max), nil
	}
	if val < min || val > max {
		return makeRange(min, max), nil
	}
	return []int{val}, nil
}

// makeRange creates a slice of integers from start to end inclusive
func makeRange(start, end int) []int {
	values := make([]int, end-start+1)
	for i := range values {
		values[i] = start + i
	}
	return values
}

// unique removes duplicates and sorts
func unique(values []int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// Matches checks if the given time matches the cron schedule
func (c *CronSchedule) Matches(t time.Time) bool {
	if c == nil {
		return true // No schedule means always matches
	}

	minute := t.Minute()
	hour := t.Hour()
	day := t.Day()
	month := int(t.Month())
	weekday := int(t.Weekday())

	return contains(c.minutes, minute) &&
		contains(c.hours, hour) &&
		contains(c.daysOfMonth, day) &&
		contains(c.months, month) &&
		contains(c.daysOfWeek, weekday)
}

// contains checks if a value is in a slice
func contains(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

// String returns the original cron expression
func (c *CronSchedule) String() string {
	if c == nil {
		return ""
	}
	return c.raw
}
