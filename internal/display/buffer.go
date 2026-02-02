package display

import (
	"strings"
	"unicode/utf8"
)

// Buffer represents a character buffer for the display
type Buffer struct {
	width  int
	height int
	cells  [][]rune
	prev   [][]rune // previous state for change detection
}

// NewBuffer creates a new display buffer
func NewBuffer(width, height int) *Buffer {
	cells := make([][]rune, height)
	prev := make([][]rune, height)
	for i := range cells {
		cells[i] = make([]rune, width)
		prev[i] = make([]rune, width)
		for j := range cells[i] {
			cells[i][j] = ' '
			prev[i][j] = 0 // use null to force initial draw
		}
	}
	return &Buffer{
		width:  width,
		height: height,
		cells:  cells,
		prev:   prev,
	}
}

// Width returns the buffer width
func (b *Buffer) Width() int {
	return b.width
}

// Height returns the buffer height
func (b *Buffer) Height() int {
	return b.height
}

// Clear fills the buffer with spaces
func (b *Buffer) Clear() {
	for i := range b.cells {
		for j := range b.cells[i] {
			b.cells[i][j] = ' '
		}
	}
}

// WriteAt writes text at the specified position, truncating if necessary
func (b *Buffer) WriteAt(row, col int, text string) {
	if row < 0 || row >= b.height || col < 0 || col >= b.width {
		return
	}

	runes := []rune(text)
	for i, r := range runes {
		if col+i >= b.width {
			break
		}
		b.cells[row][col+i] = r
	}
}

// WriteMultiline writes text across multiple rows starting at the specified position
func (b *Buffer) WriteMultiline(row, col, width, height int, text string) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if i >= height || row+i >= b.height {
			break
		}
		// Truncate or pad line to width
		lineRunes := []rune(line)
		if len(lineRunes) > width {
			lineRunes = lineRunes[:width]
		}
		b.WriteAt(row+i, col, string(lineRunes))
	}
}

// GetRow returns the content of a specific row as a string
func (b *Buffer) GetRow(row int) string {
	if row < 0 || row >= b.height {
		return ""
	}
	return string(b.cells[row])
}

// GetCell returns the rune at the specified position
func (b *Buffer) GetCell(row, col int) rune {
	if row < 0 || row >= b.height || col < 0 || col >= b.width {
		return ' '
	}
	return b.cells[row][col]
}

// HasChanged returns true if the cell at (row, col) differs from previous state
func (b *Buffer) HasChanged(row, col int) bool {
	if row < 0 || row >= b.height || col < 0 || col >= b.width {
		return false
	}
	return b.cells[row][col] != b.prev[row][col]
}

// Commit saves current state as previous (call after refresh)
func (b *Buffer) Commit() {
	for i := range b.cells {
		copy(b.prev[i], b.cells[i])
	}
}

// ChangedCells returns a list of (row, col, rune) for all changed cells
type CellChange struct {
	Row  int
	Col  int
	Char rune
}

// GetChanges returns all cells that differ from previous state
func (b *Buffer) GetChanges() []CellChange {
	var changes []CellChange
	for row := 0; row < b.height; row++ {
		for col := 0; col < b.width; col++ {
			if b.cells[row][col] != b.prev[row][col] {
				changes = append(changes, CellChange{
					Row:  row,
					Col:  col,
					Char: b.cells[row][col],
				})
			}
		}
	}
	return changes
}

// RowChange represents a changed row with optimized write strategy
type RowChange struct {
	Row      int
	StartCol int    // first column to write from
	Content  string // content to write (from StartCol to end of changes)
}

// GetRowChanges returns changes optimized for row-based writes.
// If a row has more than threshold changes, or non-contiguous changes,
// it returns the whole row from the first change. This minimizes
// SetPosition calls on HD44780 displays.
func (b *Buffer) GetRowChanges(threshold int) []RowChange {
	var changes []RowChange

	for row := 0; row < b.height; row++ {
		firstChange := -1
		lastChange := -1
		changeCount := 0

		// Find first change, last change, and count
		for col := 0; col < b.width; col++ {
			if b.cells[row][col] != b.prev[row][col] {
				if firstChange == -1 {
					firstChange = col
				}
				lastChange = col
				changeCount++
			}
		}

		if changeCount == 0 {
			continue
		}

		// Decide strategy: if many changes or spanning wide range, write full segment
		span := lastChange - firstChange + 1
		if changeCount >= threshold || changeCount > 1 && span > changeCount*2 {
			// Write from first change to end of row (simpler than calculating optimal end)
			changes = append(changes, RowChange{
				Row:      row,
				StartCol: firstChange,
				Content:  string(b.cells[row][firstChange:]),
			})
		} else {
			// Few contiguous changes - still write as segment for simplicity
			changes = append(changes, RowChange{
				Row:      row,
				StartCol: firstChange,
				Content:  string(b.cells[row][firstChange : lastChange+1]),
			})
		}
	}

	return changes
}

// CenterText centers text within the given width
func CenterText(text string, width int) string {
	textLen := utf8.RuneCountInString(text)
	if textLen >= width {
		runes := []rune(text)
		return string(runes[:width])
	}
	padding := (width - textLen) / 2
	return strings.Repeat(" ", padding) + text + strings.Repeat(" ", width-padding-textLen)
}

// PadRight pads text to the given width
func PadRight(text string, width int) string {
	textLen := utf8.RuneCountInString(text)
	if textLen >= width {
		runes := []rune(text)
		return string(runes[:width])
	}
	return text + strings.Repeat(" ", width-textLen)
}

// WrapText wraps text to fit within the given width, respecting word boundaries
func WrapText(text string, width int) []string {
	if width <= 0 {
		return nil
	}

	var lines []string

	// First split by existing newlines
	paragraphs := strings.Split(text, "\n")

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			lines = append(lines, "")
			continue
		}

		// Wrap each paragraph
		wrapped := wrapParagraph(para, width)
		lines = append(lines, wrapped...)
	}

	return lines
}

// wrapParagraph wraps a single paragraph (no newlines) to width
func wrapParagraph(text string, width int) []string {
	var lines []string
	words := strings.Fields(text)

	if len(words) == 0 {
		return lines
	}

	currentLine := ""

	for _, word := range words {
		wordLen := utf8.RuneCountInString(word)

		// If word itself is longer than width, break it
		if wordLen > width {
			// Flush current line if not empty
			if currentLine != "" {
				lines = append(lines, currentLine)
				currentLine = ""
			}
			// Break long word across lines
			runes := []rune(word)
			for len(runes) > 0 {
				take := width
				if take > len(runes) {
					take = len(runes)
				}
				lines = append(lines, string(runes[:take]))
				runes = runes[take:]
			}
			continue
		}

		if currentLine == "" {
			currentLine = word
		} else {
			// Check if word fits on current line (with space)
			newLen := utf8.RuneCountInString(currentLine) + 1 + wordLen
			if newLen <= width {
				currentLine += " " + word
			} else {
				// Start new line
				lines = append(lines, currentLine)
				currentLine = word
			}
		}
	}

	// Don't forget the last line
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return lines
}
