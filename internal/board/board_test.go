package board

import "testing"

func sampleLevel5x5() *Level {
	return &Level{
		ID:   1,
		Name: "Shallow Springs I",
		Tier: "5x5",
		Size: 5,
		Regions: [][]int{
			{0, 1, 1, 1, 1},
			{2, 2, 1, 3, 1},
			{2, 2, 3, 3, 1},
			{2, 4, 3, 3, 1},
			{4, 4, 4, 4, 4},
		},
	}
}

func TestNewBoardValidation(t *testing.T) {
	if _, err := NewBoard(nil); err == nil {
		t.Fatal("expected error for nil level")
	}

	if _, err := NewBoard(&Level{Size: 0}); err == nil {
		t.Fatal("expected error for zero size")
	}

	if _, err := NewBoard(&Level{
		Size:    2,
		Regions: [][]int{{0, 1}},
	}); err == nil {
		t.Fatal("expected error for mismatched row count")
	}

	if _, err := NewBoard(&Level{
		Size:    2,
		Regions: [][]int{{0, 1}, {0}},
	}); err == nil {
		t.Fatal("expected error for mismatched column count")
	}

	if _, err := NewBoard(&Level{
		Size:    2,
		Regions: [][]int{{0, 2}, {1, 1}},
	}); err == nil {
		t.Fatal("expected error for out-of-bounds region id")
	}

	b, err := NewBoard(sampleLevel5x5())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Size != 5 || b.QueenCount() != 0 {
		t.Fatalf("unexpected initial board state: size=%d queens=%d", b.Size, b.QueenCount())
	}
}

func TestCellMutationsAndBounds(t *testing.T) {
	b, _ := NewBoard(sampleLevel5x5())

	if b.InBounds(-1, 0) || b.InBounds(0, 5) || !b.InBounds(4, 4) {
		t.Fatal("InBounds returned unexpected result")
	}
	if b.State(-1, 0) != StateEmpty || b.Region(-1, 0) != -1 {
		t.Fatal("out-of-bounds getters should return safe defaults")
	}
	if b.SetCell(-1, 0, StateCross) {
		t.Fatal("SetCell should return false out of bounds")
	}

	if !b.CycleCell(0, 0) || b.State(0, 0) != StateCross {
		t.Fatal("expected StateEmpty -> StateCross")
	}
	if !b.CycleCell(0, 0) || b.State(0, 0) != StateQueen {
		t.Fatal("expected StateCross -> StateQueen")
	}
	if !b.CycleCell(0, 0) || b.State(0, 0) != StateEmpty {
		t.Fatal("expected StateQueen -> StateEmpty")
	}

	if !b.ToggleCross(1, 1) || b.State(1, 1) != StateCross {
		t.Fatal("ToggleCross should set StateCross on empty cell")
	}
	if !b.ToggleCross(1, 1) || b.State(1, 1) != StateEmpty {
		t.Fatal("ToggleCross should clear StateCross back to StateEmpty")
	}
}

func TestValidateConflictsAndSolved(t *testing.T) {
	t.Run("row conflict", func(t *testing.T) {
		b, _ := NewBoard(sampleLevel5x5())
		b.SetCell(0, 0, StateQueen)
		b.SetCell(0, 3, StateQueen)
		res := b.Validate()
		if res.Solved || len(res.Conflicts) != 2 {
			t.Fatalf("expected 2 row conflicts, got solved=%v conflicts=%v", res.Solved, res.Conflicts)
		}
	})

	t.Run("column conflict", func(t *testing.T) {
		b, _ := NewBoard(sampleLevel5x5())
		b.SetCell(0, 1, StateQueen)
		b.SetCell(4, 1, StateQueen)
		res := b.Validate()
		if res.Solved || len(res.Conflicts) != 2 {
			t.Fatalf("expected 2 column conflicts, got solved=%v conflicts=%v", res.Solved, res.Conflicts)
		}
	})

	t.Run("region conflict", func(t *testing.T) {
		b, _ := NewBoard(sampleLevel5x5())
		b.SetCell(0, 2, StateQueen)
		b.SetCell(2, 4, StateQueen)
		res := b.Validate()
		if res.Solved || len(res.Conflicts) != 2 {
			t.Fatalf("expected 2 region conflicts, got solved=%v conflicts=%v", res.Solved, res.Conflicts)
		}
	})

	t.Run("diagonal adjacency conflict", func(t *testing.T) {
		b, _ := NewBoard(sampleLevel5x5())
		b.SetCell(0, 0, StateQueen)
		b.SetCell(1, 1, StateQueen)
		res := b.Validate()
		if res.Solved || len(res.Conflicts) != 2 {
			t.Fatalf("expected 2 diagonal conflicts, got solved=%v conflicts=%v", res.Solved, res.Conflicts)
		}
	})

	t.Run("valid unique solution", func(t *testing.T) {
		b, _ := NewBoard(sampleLevel5x5())
		solution := []Coord{
			{Row: 0, Col: 0},
			{Row: 1, Col: 3},
			{Row: 2, Col: 1},
			{Row: 3, Col: 4},
			{Row: 4, Col: 2},
		}
		for _, q := range solution {
			b.SetCell(q.Row, q.Col, StateQueen)
		}
		res := b.Validate()
		if !res.Solved || len(res.Conflicts) != 0 || !b.IsSolved() {
			t.Fatalf("expected solved board, got solved=%v conflicts=%v", res.Solved, res.Conflicts)
		}
	})
}

func TestUndoSingleBatchAndReset(t *testing.T) {
	b, _ := NewBoard(sampleLevel5x5())

	if b.CanUndo() || b.Undo() {
		t.Fatal("new board should have empty undo stack")
	}

	b.SetCell(0, 0, StateCross)
	b.SetCell(0, 0, StateQueen)
	if !b.CanUndo() || !b.Undo() || b.State(0, 0) != StateCross {
		t.Fatal("first undo should revert StateQueen to StateCross")
	}
	if !b.Undo() || b.State(0, 0) != StateEmpty {
		t.Fatal("second undo should revert StateCross to StateEmpty")
	}

	b.BeginBatch()
	b.SetCell(1, 0, StateCross)
	b.SetCell(1, 1, StateCross)
	b.SetCell(1, 2, StateCross)
	b.SetCell(1, 2, StateEmpty)
	b.EndBatch()

	if !b.Undo() {
		t.Fatal("batch undo should succeed")
	}
	if b.State(1, 0) != StateEmpty || b.State(1, 1) != StateEmpty || b.State(1, 2) != StateEmpty {
		t.Fatal("batch undo should revert all cells in stroke simultaneously")
	}
	if b.CanUndo() {
		t.Fatal("undo stack should be empty after reverting single batch")
	}

	b.SetCell(2, 2, StateQueen)
	b.SetCell(3, 3, StateCross)
	if !b.Reset() || b.QueenCount() != 0 {
		t.Fatal("Reset should clear board")
	}
	if !b.Undo() || b.State(2, 2) != StateQueen || b.State(3, 3) != StateCross {
		t.Fatal("Undo after Reset should restore pre-reset board state")
	}

	b.ClearHistory()
	if b.CanUndo() {
		t.Fatal("ClearHistory should empty undo stack")
	}
}

func TestParseLevelSchema(t *testing.T) {
	validJSON := []byte(`{
		"id": 1,
		"name": "Test",
		"tier": "3x3",
		"size": 3,
		"regions": [
			[0, 1, 1],
			[0, 2, 1],
			[2, 2, 2]
		]
	}`)
	lvl, err := ParseLevel(validJSON)
	if err != nil || lvl.Size != 3 {
		t.Fatalf("expected valid level, got err=%v", err)
	}

	missingRegionJSON := []byte(`{
		"id": 2,
		"name": "Invalid",
		"tier": "3x3",
		"size": 3,
		"regions": [
			[0, 0, 0],
			[1, 1, 1],
			[0, 1, 0]
		]
	}`)
	if _, err := ParseLevel(missingRegionJSON); err == nil {
		t.Fatal("expected error when region id 2 has zero cells")
	}
}