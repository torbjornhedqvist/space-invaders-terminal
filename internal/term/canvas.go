package term

import "github.com/gdamore/tcell/v2"

// Canvas is anything the drawing functions can draw on. tcell.Screen and
// *Buffer both implement it.
type Canvas interface {
	SetContent(x, y int, primary rune, combining []rune, style tcell.Style)
}

type bufCell struct {
	r     rune
	style tcell.Style
}

// Buffer is an off-screen frame. Drawing a whole frame into a Buffer and then
// copying it to the screen with Flush, instead of clearing the screen and
// drawing directly, lets tcell send only the cells that really changed: tcell
// marks a cell dirty whenever new content differs from the cell's current
// content, and after a Clear that is a blank, so every visible cell would be
// resent on every frame.
type Buffer struct {
	w, h  int
	cells []bufCell
	prev  []bufCell // what the last Flush wrote; nil forces a full flush
}

// MaxBufferDim bounds each side of a Buffer so absurd terminal sizes cannot
// cause huge allocations or flushes; cells beyond it are simply not drawn.
const MaxBufferDim = 1024

// Resize sets the buffer size (clamped to 0..MaxBufferDim) and clears it.
func (b *Buffer) Resize(w, h int) {
	w = min(max(w, 0), MaxBufferDim)
	h = min(max(h, 0), MaxBufferDim)
	b.w, b.h = w, h
	b.cells = make([]bufCell, w*h)
	b.prev = nil
	b.Clear()
}

// Invalidate makes the next Flush write every cell, e.g. after the screen
// was cleared or resized behind the buffer's back.
func (b *Buffer) Invalidate() { b.prev = nil }

// Size returns the buffer size.
func (b *Buffer) Size() (int, int) { return b.w, b.h }

// Clear blanks every cell.
func (b *Buffer) Clear() {
	for i := range b.cells {
		b.cells[i] = bufCell{r: ' ', style: tcell.StyleDefault}
	}
}

// SetContent implements Canvas. Writes outside the buffer are ignored.
func (b *Buffer) SetContent(x, y int, r rune, _ []rune, style tcell.Style) {
	if x < 0 || y < 0 || x >= b.w || y >= b.h {
		return
	}
	b.cells[y*b.w+x] = bufCell{r: r, style: style}
}

// At returns the rune and style at (x, y), or a blank outside the buffer.
func (b *Buffer) At(x, y int) (rune, tcell.Style) {
	if x < 0 || y < 0 || x >= b.w || y >= b.h {
		return ' ', tcell.StyleDefault
	}
	c := b.cells[y*b.w+x]
	return c.r, c.style
}

// Flush writes to s every cell that differs from the previous Flush (all
// cells the first time and after Resize or Invalidate). It never clears s.
func (b *Buffer) Flush(s Canvas) {
	full := len(b.prev) != len(b.cells)
	for i, c := range b.cells {
		if !full && b.prev[i] == c {
			continue
		}
		s.SetContent(i%b.w, i/b.w, c.r, nil, c.style)
	}
	if full {
		b.prev = make([]bufCell, len(b.cells))
	}
	copy(b.prev, b.cells)
}
