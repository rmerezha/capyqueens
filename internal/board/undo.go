package board

type cellChange struct {
	row  int
	col  int
	prev CellState
	next CellState
}

type undoAction struct {
	changes []cellChange
}

func (b *Board) recordChange(r, c int, prev, next CellState) {
	if !b.inBatch {
		b.undoStack = append(b.undoStack, undoAction{
			changes: []cellChange{
				{row: r, col: c, prev: prev, next: next},
			},
		})
		return
	}

	for i := range b.activeBatch {
		if b.activeBatch[i].row == r && b.activeBatch[i].col == c {
			if b.activeBatch[i].prev == next {
				b.activeBatch = append(b.activeBatch[:i], b.activeBatch[i+1:]...)
			} else {
				b.activeBatch[i].next = next
			}
			return
		}
	}

	b.activeBatch = append(b.activeBatch, cellChange{
		row:  r,
		col:  c,
		prev: prev,
		next: next,
	})
}

// BeginBatch groups subsequent cell mutations (such as a drag-to-mark stroke)
// into a single atomic undo entry until EndBatch is called.
func (b *Board) BeginBatch() {
	if b.inBatch {
		b.EndBatch()
	}
	b.inBatch = true
	b.activeBatch = nil
}

// EndBatch commits the active batch of cell mutations onto the undo stack.
func (b *Board) EndBatch() {
	if !b.inBatch {
		return
	}
	b.inBatch = false
	if len(b.activeBatch) > 0 {
		b.undoStack = append(b.undoStack, undoAction{changes: b.activeBatch})
	}
	b.activeBatch = nil
}

// CanUndo reports whether there is at least one action available to revert.
func (b *Board) CanUndo() bool {
	return len(b.undoStack) > 0
}

// Undo reverts the most recent move or batched drag stroke and returns true
// if a state change occurred.
func (b *Board) Undo() bool {
	if b.inBatch {
		b.EndBatch()
	}
	if len(b.undoStack) == 0 {
		return false
	}

	lastIdx := len(b.undoStack) - 1
	action := b.undoStack[lastIdx]
	b.undoStack[lastIdx] = undoAction{}
	b.undoStack = b.undoStack[:lastIdx]

	for i := len(action.changes) - 1; i >= 0; i-- {
		ch := action.changes[i]
		b.Cells[ch.row][ch.col] = ch.prev
	}
	return true
}

// ClearHistory discards all recorded undo steps and resets any open batch.
func (b *Board) ClearHistory() {
	b.inBatch = false
	b.activeBatch = nil
	b.undoStack = nil
}