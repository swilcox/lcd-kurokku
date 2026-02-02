//go:build !linux
// +build !linux

package display

import (
	"context"
	"fmt"
)

// LCDDisplay is a stub for non-Linux platforms
type LCDDisplay struct {
	width   int
	height  int
	bus     int
	address uint8
	buffer  *Buffer
}

// NewLCDDisplay creates a stub LCD display (not functional on non-Linux)
func NewLCDDisplay(width, height, bus int, address uint8) *LCDDisplay {
	return &LCDDisplay{
		width:   width,
		height:  height,
		bus:     bus,
		address: address,
		buffer:  NewBuffer(width, height),
	}
}

// Init returns an error on non-Linux platforms
func (l *LCDDisplay) Init(ctx context.Context) error {
	return fmt.Errorf("LCD display is only supported on Linux/Raspberry Pi")
}

// GetDimensions returns the display dimensions
func (l *LCDDisplay) GetDimensions() Dimensions {
	return Dimensions{Width: l.width, Height: l.height}
}

// WriteAt is a no-op stub
func (l *LCDDisplay) WriteAt(row, col int, text string) error {
	return fmt.Errorf("LCD display is only supported on Linux/Raspberry Pi")
}

// Clear is a no-op stub
func (l *LCDDisplay) Clear() error {
	return fmt.Errorf("LCD display is only supported on Linux/Raspberry Pi")
}

// Refresh is a no-op stub
func (l *LCDDisplay) Refresh() error {
	return fmt.Errorf("LCD display is only supported on Linux/Raspberry Pi")
}

// Close is a no-op stub
func (l *LCDDisplay) Close() error {
	return nil
}

// GetBuffer returns the display buffer
func (l *LCDDisplay) GetBuffer() *Buffer {
	return l.buffer
}

// SetCustomChar is a stub
func (l *LCDDisplay) SetCustomChar(slot int, char CustomChar) error {
	return fmt.Errorf("LCD display is only supported on Linux/Raspberry Pi")
}

// WriteCustomChar is a stub
func (l *LCDDisplay) WriteCustomChar(row, col, slot int) error {
	return fmt.Errorf("LCD display is only supported on Linux/Raspberry Pi")
}
