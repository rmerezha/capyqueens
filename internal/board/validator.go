package board

// ValidationResult summarizes rule violations and completion status for a board.
type ValidationResult struct {
	Conflicts []Coord
	Solved    bool
}

// Validate checks all placed Capybara Queens against the four placement rules:
// unique row, unique column, unique region, and no 8-neighbor adjacency.
func (b *Board) Validate() ValidationResult {
	var queens []Coord
	for r := 0; r < b.Size; r++ {
		for c := 0; c < b.Size; c++ {
			if b.Cells[r][c] == StateQueen {
				queens = append(queens, Coord{Row: r, Col: c})
			}
		}
	}

	conflictGrid := make([][]bool, b.Size)
	for r := 0; r < b.Size; r++ {
		conflictGrid[r] = make([]bool, b.Size)
	}

	for i := 0; i < len(queens); i++ {
		for j := i + 1; j < len(queens); j++ {
			q1 := queens[i]
			q2 := queens[j]
			if b.queensConflict(q1, q2) {
				conflictGrid[q1.Row][q1.Col] = true
				conflictGrid[q2.Row][q2.Col] = true
			}
		}
	}

	var conflicts []Coord
	for _, q := range queens {
		if conflictGrid[q.Row][q.Col] {
			conflicts = append(conflicts, q)
		}
	}

	return ValidationResult{
		Conflicts: conflicts,
		Solved:    len(queens) == b.Size && len(conflicts) == 0,
	}
}

// IsSolved reports whether exactly Size queens are placed with zero conflicts.
func (b *Board) IsSolved() bool {
	return b.Validate().Solved
}

func (b *Board) queensConflict(q1, q2 Coord) bool {
	if q1.Row == q2.Row {
		return true
	}
	if q1.Col == q2.Col {
		return true
	}
	if b.Regions[q1.Row][q1.Col] == b.Regions[q2.Row][q2.Col] {
		return true
	}
	if absInt(q1.Row-q2.Row) <= 1 && absInt(q1.Col-q2.Col) <= 1 {
		return true
	}
	return false
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}