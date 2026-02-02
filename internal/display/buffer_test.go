package display

import (
	"testing"
)

func TestNewBuffer(t *testing.T) {
	buf := NewBuffer(20, 4)

	if buf.Width() != 20 {
		t.Errorf("expected width 20, got %d", buf.Width())
	}

	if buf.Height() != 4 {
		t.Errorf("expected height 4, got %d", buf.Height())
	}

	// All cells should be spaces
	for row := 0; row < 4; row++ {
		for col := 0; col < 20; col++ {
			if ch := buf.GetCell(row, col); ch != ' ' {
				t.Errorf("expected space at (%d,%d), got %q", row, col, ch)
			}
		}
	}
}

func TestBufferWriteAt(t *testing.T) {
	buf := NewBuffer(20, 4)

	buf.WriteAt(0, 0, "Hello")
	row := buf.GetRow(0)

	if row[:5] != "Hello" {
		t.Errorf("expected 'Hello' at start, got %q", row[:5])
	}

	// Rest should be spaces
	if row[5:] != "               " {
		t.Errorf("expected spaces after 'Hello', got %q", row[5:])
	}
}

func TestBufferWriteAtTruncation(t *testing.T) {
	buf := NewBuffer(10, 2)

	buf.WriteAt(0, 0, "Hello, World!")
	row := buf.GetRow(0)

	if row != "Hello, Wor" {
		t.Errorf("expected truncation to 'Hello, Wor', got %q", row)
	}
}

func TestBufferWriteAtOffset(t *testing.T) {
	buf := NewBuffer(20, 4)

	buf.WriteAt(1, 5, "Test")
	row := buf.GetRow(1)

	if row != "     Test           " {
		t.Errorf("expected '     Test           ', got %q", row)
	}
}

func TestBufferClear(t *testing.T) {
	buf := NewBuffer(20, 4)

	buf.WriteAt(0, 0, "Something")
	buf.Clear()

	row := buf.GetRow(0)
	if row != "                    " {
		t.Errorf("expected all spaces after clear, got %q", row)
	}
}

func TestCenterText(t *testing.T) {
	tests := []struct {
		text     string
		width    int
		expected string
	}{
		{"Hi", 10, "    Hi    "},
		{"Hello", 5, "Hello"},
		{"Long text here", 10, "Long text "},
		{"X", 5, "  X  "},
	}

	for _, tc := range tests {
		result := CenterText(tc.text, tc.width)
		if result != tc.expected {
			t.Errorf("CenterText(%q, %d) = %q, want %q", tc.text, tc.width, result, tc.expected)
		}
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		text     string
		width    int
		expected string
	}{
		{"Hi", 10, "Hi        "},
		{"Hello", 5, "Hello"},
		{"Long text here", 10, "Long text "},
	}

	for _, tc := range tests {
		result := PadRight(tc.text, tc.width)
		if result != tc.expected {
			t.Errorf("PadRight(%q, %d) = %q, want %q", tc.text, tc.width, result, tc.expected)
		}
	}
}

func TestBufferMultiline(t *testing.T) {
	buf := NewBuffer(20, 4)

	buf.WriteMultiline(0, 0, 20, 3, "Line 1\nLine 2\nLine 3")

	if row := buf.GetRow(0); row[:6] != "Line 1" {
		t.Errorf("row 0: expected 'Line 1', got %q", row[:6])
	}
	if row := buf.GetRow(1); row[:6] != "Line 2" {
		t.Errorf("row 1: expected 'Line 2', got %q", row[:6])
	}
	if row := buf.GetRow(2); row[:6] != "Line 3" {
		t.Errorf("row 2: expected 'Line 3', got %q", row[:6])
	}
}

func TestBufferOutOfBounds(t *testing.T) {
	buf := NewBuffer(10, 2)

	// These should not panic
	buf.WriteAt(-1, 0, "test")
	buf.WriteAt(5, 0, "test")
	buf.WriteAt(0, -1, "test")
	buf.WriteAt(0, 15, "test")

	// GetCell out of bounds should return space
	if ch := buf.GetCell(-1, 0); ch != ' ' {
		t.Errorf("expected space for out of bounds, got %q", ch)
	}
	if ch := buf.GetCell(5, 0); ch != ' ' {
		t.Errorf("expected space for out of bounds, got %q", ch)
	}
}
