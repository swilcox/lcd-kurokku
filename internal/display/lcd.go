//go:build linux
// +build linux

package display

import (
	"context"
	"fmt"
	"sync"

	i2c "github.com/d2r2/go-i2c"
	"github.com/d2r2/go-hd44780"
)

// LCDDisplay implements Display for a real HD44780 LCD over I2C
type LCDDisplay struct {
	width   int
	height  int
	bus     int
	address uint8
	i2c     *i2c.I2C
	lcd     *hd44780.Lcd
	buffer  *Buffer
	mu      sync.Mutex
}

// NewLCDDisplay creates a new hardware LCD display
func NewLCDDisplay(width, height, bus int, address uint8) *LCDDisplay {
	return &LCDDisplay{
		width:   width,
		height:  height,
		bus:     bus,
		address: address,
		buffer:  NewBuffer(width, height),
	}
}

// Init initializes the I2C connection and LCD
func (l *LCDDisplay) Init(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Open I2C connection
	i2cConn, err := i2c.NewI2C(l.address, l.bus)
	if err != nil {
		return fmt.Errorf("failed to open I2C bus %d at address 0x%02X: %w", l.bus, l.address, err)
	}
	l.i2c = i2cConn

	// Determine LCD type based on dimensions
	var lcdType hd44780.LcdType
	switch {
	case l.width == 20 && l.height == 4:
		lcdType = hd44780.LCD_20x4
	case l.width == 16 && l.height == 2:
		lcdType = hd44780.LCD_16x2
	default:
		lcdType = hd44780.LCD_20x4
	}

	// Create LCD instance
	lcd, err := hd44780.NewLcd(l.i2c, lcdType)
	if err != nil {
		l.i2c.Close()
		return fmt.Errorf("failed to initialize LCD: %w", err)
	}
	l.lcd = lcd

	// Enable backlight and clear
	l.lcd.BacklightOn()
	l.lcd.Clear()

	return nil
}

// GetDimensions returns the display dimensions
func (l *LCDDisplay) GetDimensions() Dimensions {
	return Dimensions{Width: l.width, Height: l.height}
}

// WriteAt writes text at the specified position
func (l *LCDDisplay) WriteAt(row, col int, text string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.buffer.WriteAt(row, col, text)
	return nil
}

// Clear clears the display buffer
func (l *LCDDisplay) Clear() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.buffer.Clear()
	return nil
}

// Refresh writes the buffer content to the LCD
func (l *LCDDisplay) Refresh() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.lcd == nil {
		return fmt.Errorf("LCD not initialized")
	}

	// Use row-based changes - if more than 3 changes in a row, write the whole segment
	// This minimizes SetPosition calls which have I2C overhead
	changes := l.buffer.GetRowChanges(3)
	for _, c := range changes {
		l.lcd.SetPosition(c.Row, c.StartCol)
		// Map Unicode characters to HD44780 character set and write as raw bytes
		mapped := mapToLCDCharset(c.Content)
		l.lcd.Write(mapped)
	}

	// Commit changes so next refresh only updates new changes
	l.buffer.Commit()

	return nil
}

// mapToLCDCharset converts Unicode characters to HD44780 byte codes
func mapToLCDCharset(s string) []byte {
	// HD44780 character mappings
	replacements := map[rune]byte{
		'°': 0xDF, // Degree symbol
		'→': 0x7E, // Right arrow
		'←': 0x7F, // Left arrow
		'█': 0xFF, // Full block
	}

	result := make([]byte, 0, len(s))
	for _, r := range s {
		if mapped, ok := replacements[r]; ok {
			result = append(result, mapped)
		} else if r < 128 {
			// ASCII characters pass through
			result = append(result, byte(r))
		} else {
			// Unknown characters become '?'
			result = append(result, '?')
		}
	}
	return result
}

// Close releases the I2C connection
func (l *LCDDisplay) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.lcd != nil {
		l.lcd.BacklightOff()
		l.lcd.Clear()
	}

	if l.i2c != nil {
		return l.i2c.Close()
	}

	return nil
}

// GetBuffer returns the display buffer
func (l *LCDDisplay) GetBuffer() *Buffer {
	return l.buffer
}

// SetCustomChar uploads a custom character to CGRAM slot (0-7)
func (l *LCDDisplay) SetCustomChar(slot int, char CustomChar) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.lcd == nil {
		return fmt.Errorf("LCD not initialized")
	}
	if slot < 0 || slot > 7 {
		return fmt.Errorf("invalid slot %d, must be 0-7", slot)
	}

	// Set CGRAM address: 0x40 | (slot * 8)
	cgramAddr := byte(0x40) | byte(slot*8)
	if err := l.lcd.Command(cgramAddr); err != nil {
		return fmt.Errorf("failed to set CGRAM address: %w", err)
	}

	// Write the 8 bytes of character data
	if _, err := l.lcd.Write(char[:]); err != nil {
		return fmt.Errorf("failed to write character data: %w", err)
	}

	return nil
}

// WriteCustomChar writes a custom character (slot 0-7) at the given position
func (l *LCDDisplay) WriteCustomChar(row, col, slot int) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if slot < 0 || slot > 7 {
		return fmt.Errorf("invalid slot %d, must be 0-7", slot)
	}

	// Custom characters are accessed by writing their slot number (0-7)
	l.buffer.WriteAt(row, col, string(rune(slot)))
	return nil
}
