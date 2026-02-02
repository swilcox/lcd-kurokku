package display

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/gdamore/tcell/v2"
)

// VirtualDisplay simulates an LCD in the terminal using tcell
type VirtualDisplay struct {
	width       int
	height      int
	screen      tcell.Screen
	buffer      *Buffer
	mu          sync.Mutex
	quitChan    chan struct{}
	frameDrawn  bool
	customChars [8]CustomChar
}

// NewVirtualDisplay creates a new terminal-based LCD simulator
func NewVirtualDisplay(width, height int) *VirtualDisplay {
	return &VirtualDisplay{
		width:    width,
		height:   height,
		buffer:   NewBuffer(width, height),
		quitChan: make(chan struct{}),
	}
}

// Init initializes the tcell screen
func (v *VirtualDisplay) Init(ctx context.Context) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("failed to create screen: %w", err)
	}

	if err := screen.Init(); err != nil {
		return fmt.Errorf("failed to init screen: %w", err)
	}

	v.screen = screen
	v.screen.Clear()

	// Start event handler for quit detection
	go v.handleEvents(ctx)

	// Draw initial frame and show
	v.drawFrame()
	v.drawContent()
	v.screen.Show()

	return nil
}

// GetDimensions returns the display dimensions
func (v *VirtualDisplay) GetDimensions() Dimensions {
	return Dimensions{Width: v.width, Height: v.height}
}

// WriteAt writes text at the specified position
func (v *VirtualDisplay) WriteAt(row, col int, text string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.buffer.WriteAt(row, col, text)
	return nil
}

// Clear clears the display
func (v *VirtualDisplay) Clear() error {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.buffer.Clear()
	return nil
}

// Refresh updates the screen with the current buffer contents
func (v *VirtualDisplay) Refresh() error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if !v.frameDrawn {
		v.drawFrame()
		v.frameDrawn = true
	}
	v.drawContent()
	v.screen.Show()
	return nil
}

// Close shuts down the virtual display
func (v *VirtualDisplay) Close() error {
	select {
	case <-v.quitChan:
		// Already closed
	default:
		close(v.quitChan)
	}
	if v.screen != nil {
		v.screen.Fini()
	}
	return nil
}

// QuitChan returns a channel that closes when the user wants to quit
func (v *VirtualDisplay) QuitChan() <-chan struct{} {
	return v.quitChan
}

// drawFrame draws the LCD frame border using ASCII characters for compatibility
func (v *VirtualDisplay) drawFrame() {
	frameStyle := tcell.StyleDefault.Foreground(tcell.ColorGreen).Background(tcell.ColorBlack)
	titleStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack).Bold(true)
	bgStyle := tcell.StyleDefault.Background(tcell.ColorBlack)

	// Clear the drawing area first
	for y := 0; y < v.height+6; y++ {
		for x := 0; x < v.width+4; x++ {
			v.screen.SetContent(x, y, ' ', nil, bgStyle)
		}
	}

	// Title
	title := " LCD-Kurokku Virtual Display "
	for i, r := range title {
		v.screen.SetContent(1+i, 0, r, nil, titleStyle)
	}

	// Top border: +--------------------+
	v.screen.SetContent(0, 1, '+', nil, frameStyle)
	for i := 1; i <= v.width; i++ {
		v.screen.SetContent(i, 1, '-', nil, frameStyle)
	}
	v.screen.SetContent(v.width+1, 1, '+', nil, frameStyle)

	// Side borders: |                    |
	for row := 0; row < v.height; row++ {
		v.screen.SetContent(0, row+2, '|', nil, frameStyle)
		v.screen.SetContent(v.width+1, row+2, '|', nil, frameStyle)
	}

	// Bottom border: +--------------------+
	v.screen.SetContent(0, v.height+2, '+', nil, frameStyle)
	for i := 1; i <= v.width; i++ {
		v.screen.SetContent(i, v.height+2, '-', nil, frameStyle)
	}
	v.screen.SetContent(v.width+1, v.height+2, '+', nil, frameStyle)

	// Instructions
	instructions := "Press 'q' or Ctrl+C to quit"
	instrStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
	for i, r := range instructions {
		v.screen.SetContent(i, v.height+4, r, nil, instrStyle)
	}
}

// drawContent draws only changed characters inside the frame
func (v *VirtualDisplay) drawContent() {
	// LCD character style: bright green on dark background (LCD look)
	charStyle := tcell.StyleDefault.Foreground(tcell.ColorLime).Background(tcell.ColorDarkGreen)

	// Only draw changed characters
	changes := v.buffer.GetChanges()
	for _, c := range changes {
		v.screen.SetContent(c.Col+1, c.Row+2, c.Char, nil, charStyle)
	}

	// Commit changes so next refresh only updates new changes
	v.buffer.Commit()
}

// drawContentFull redraws all content (used after resize)
func (v *VirtualDisplay) drawContentFull() {
	charStyle := tcell.StyleDefault.Foreground(tcell.ColorLime).Background(tcell.ColorDarkGreen)

	for row := 0; row < v.height; row++ {
		for col := 0; col < v.width; col++ {
			ch := v.buffer.GetCell(row, col)
			v.screen.SetContent(col+1, row+2, ch, nil, charStyle)
		}
	}
}

// handleEvents processes keyboard input
func (v *VirtualDisplay) handleEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-v.quitChan:
			return
		default:
			ev := v.screen.PollEvent()
			if ev == nil {
				return
			}
			switch ev := ev.(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyCtrlC || ev.Rune() == 'q' || ev.Rune() == 'Q' {
					select {
					case <-v.quitChan:
						// Already closed
					default:
						close(v.quitChan)
					}
					return
				}
			case *tcell.EventResize:
				v.mu.Lock()
				v.screen.Sync()
				v.frameDrawn = false
				v.drawFrame()
				v.frameDrawn = true
				v.drawContentFull() // force full redraw after resize
				v.buffer.Commit()
				v.screen.Show()
				v.mu.Unlock()
			}
		}
	}
}

// GetBuffer returns the display buffer for direct manipulation
func (v *VirtualDisplay) GetBuffer() *Buffer {
	return v.buffer
}

// String returns a text representation of the display (for debugging)
func (v *VirtualDisplay) String() string {
	v.mu.Lock()
	defer v.mu.Unlock()

	var sb strings.Builder
	sb.WriteString("+" + strings.Repeat("-", v.width) + "+\n")
	for row := 0; row < v.height; row++ {
		sb.WriteString("|")
		sb.WriteString(v.buffer.GetRow(row))
		sb.WriteString("|\n")
	}
	sb.WriteString("+" + strings.Repeat("-", v.width) + "+")
	return sb.String()
}

// SetCustomChar stores a custom character in a slot (0-7)
func (v *VirtualDisplay) SetCustomChar(slot int, char CustomChar) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if slot < 0 || slot > 7 {
		return fmt.Errorf("invalid slot %d, must be 0-7", slot)
	}
	v.customChars[slot] = char
	return nil
}

// WriteCustomChar writes a custom character (slot 0-7) at the given position
// For virtual display, we use a placeholder character since terminal can't show 5x8 bitmaps
func (v *VirtualDisplay) WriteCustomChar(row, col, slot int) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if slot < 0 || slot > 7 {
		return fmt.Errorf("invalid slot %d, must be 0-7", slot)
	}

	// Use slot number or a special character as placeholder
	// In terminal, we can't actually render 5x8 bitmaps
	placeholders := []rune{'①', '②', '③', '④', '⑤', '⑥', '⑦', '⑧'}
	v.buffer.WriteAt(row, col, string(placeholders[slot]))
	return nil
}
