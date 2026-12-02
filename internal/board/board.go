// Package board implements the core grid model, rule validation, undo history,
// and embedded level loading for the CapyQueens logic puzzle.
package board

import "errors"

// CellState represents the player-assigned marker state of a single grid cell.
type CellState uint8

const (
	// StateEmpty indicates an unmarked sanctuary tile.
	StateEmpty CellState = iota
	// StateCross indicates a tile ruled out by the player with an X marker.
	StateCross
	// StateQueen indicates a tile occupied by a Capybara Queen.
	StateQueen
)

// Coord identifies a zero-based (Row, Col) position on the puzzle grid.
type Coord struct {
	Row int
	Col int
}

// Board holds the immutable region layout, mutable cell states, and undo stack
// for an N×N CapyQueens puzzle session.
type Board struct {
	Size        int
	Regions     [][]int
	Cells       [][]CellState
	undoStack   []undoAction
	activeBatch []cellChange
	inBatch     bool
}

// NewBoard initializes an empty N×N board from a validated Level definition.
func NewBoard(lvl *Level) (*Board, error) {
	if lvl == nil {
		return nil, errors.New("level is nil")
	}
	if lvl.Size <= 0 {
		return nil, errors.New("invalid board size")
	}
	if len(lvl.Regions) != lvl.Size {
		return nil, errors.New("invalid regions row count")
	}

	regions := make([][]int, lvl.Size)
	cells := make([][]CellState, lvl.Size)

	for r := 0; r < lvl.Size; r++ {
		if len(lvl.Regions[r]) != lvl.Size {
			return nil, errors.New("invalid regions column count")
		}
		regions[r] = make([]int, lvl.Size)
		cells[r] = make([]CellState, lvl.Size)
		for c := 0; c < lvl.Size; c++ {
			reg := lvl.Regions[r][c]
			if reg < 0 || reg >= lvl.Size {
				return nil, errors.New("region id out of bounds")
			}
			regions[r][c] = reg
			cells[r][c] = StateEmpty
		}
	}

	return &Board{
		Size:    lvl.Size,
		Regions: regions,
		Cells:   cells,
	}, nil
}

// InBounds reports whether (r, c) lies within [0, Size).
func (b *Board) InBounds(r, c int) bool {
	return r >= 0 && r < b.Size && c >= 0 && c < b.Size
}

// State returns the current CellState at (r, c), or StateEmpty if out of bounds.
func (b *Board) State(r, c int) CellState {
	if !b.InBounds(r, c) {
		return StateEmpty
	}
	return b.Cells[r][c]
}

// Region returns the region identifier at (r, c), or -1 if out of bounds.
func (b *Board) Region(r, c int) int {
	if !b.InBounds(r, c) {
		return -1
	}
	return b.Regions[r][c]
}

// SetCell updates the state of cell (r, c) and records the transition in the
// undo history. It returns false if (r, c) is out of bounds or unchanged.
func (b *Board) SetCell(r, c int, next CellState) bool {
	if !b.InBounds(r, c) {
		return false
	}
	prev := b.Cells[r][c]
	if prev == next {
		return false
	}
	b.Cells[r][c] = next
	b.recordChange(r, c, prev, next)
	return true
}

// CycleCell advances cell (r, c) through StateEmpty -> StateCross -> StateQueen -> StateEmpty.
func (b *Board) CycleCell(r, c int) bool {
	if !b.InBounds(r, c) {
		return false
	}
	var next CellState
	switch b.Cells[r][c] {
	case StateEmpty:
		next = StateCross
	case StateCross:
		next = StateQueen
	case StateQueen:
		next = StateEmpty
	}
	return b.SetCell(r, c, next)
}

// ToggleCross sets an empty cell to StateCross or clears a non-empty cell to StateEmpty.
func (b *Board) ToggleCross(r, c int) bool {
	if !b.InBounds(r, c) {
		return false
	}
	if b.Cells[r][c] == StateEmpty {
		return b.SetCell(r, c, StateCross)
	}
	return b.SetCell(r, c, StateEmpty)
}

// Reset clears all non-empty cells back to StateEmpty as a single undoable action.
// It returns false if the board was already empty.
func (b *Board) Reset() bool {
	var changes []cellChange
	for r := 0; r < b.Size; r++ {
		for c := 0; c < b.Size; c++ {
			prev := b.Cells[r][c]
			if prev != StateEmpty {
				b.Cells[r][c] = StateEmpty
				changes = append(changes, cellChange{
					row:  r,
					col:  c,
					prev: prev,
					next: StateEmpty,
				})
			}
		}
	}
	if len(changes) == 0 {
		return false
	}
	b.undoStack = append(b.undoStack, undoAction{changes: changes})
	return true
}

// QueenCount returns the total number of Capybara Queens currently placed on the board.
func (b *Board) QueenCount() int {
	count := 0
	for r := 0; r < b.Size; r++ {
		for c := 0; c < b.Size; c++ {
			if b.Cells[r][c] == StateQueen {
				count++
			}
		}
	}
	return count
}