package display

import "context"

// Dimensions represents the display size
type Dimensions struct {
	Width  int
	Height int
}

// CustomChar represents a 5x8 custom character bitmap
type CustomChar [8]byte

// Display is the interface for LCD displays (real or virtual)
type Display interface {
	Init(ctx context.Context) error
	GetDimensions() Dimensions
	WriteAt(row, col int, text string) error
	Clear() error
	Refresh() error
	Close() error
}

// CustomCharDisplay extends Display with custom character support
type CustomCharDisplay interface {
	Display
	// SetCustomChar uploads a custom character to the given slot (0-7)
	SetCustomChar(slot int, char CustomChar) error
	// WriteCustomChar writes a custom character at the given position
	WriteCustomChar(row, col, slot int) error
}
