package board

import "testing"

func countSolutions(regions [][]int, maxCount int) int {
	n := len(regions)
	usedCol := make([]bool, n)
	usedReg := make([]bool, n)
	queenCol := make([]int, n)
	for i := range queenCol {
		queenCol[i] = -1
	}

	count := 0
	var backtrack func(r int)
	backtrack = func(r int) {
		if maxCount > 0 && count >= maxCount {
			return
		}
		if r == n {
			count++
			return
		}
		for c := 0; c < n; c++ {
			if usedCol[c] {
				continue
			}
			reg := regions[r][c]
			if usedReg[reg] {
				continue
			}
			if r > 0 && absInt(c-queenCol[r-1]) <= 1 {
				continue
			}

			usedCol[c] = true
			usedReg[reg] = true
			queenCol[r] = c

			backtrack(r + 1)

			usedCol[c] = false
			usedReg[reg] = false
			queenCol[r] = -1
		}
	}

	backtrack(0)
	return count
}

func allRegionsContiguous(regions [][]int) bool {
	n := len(regions)
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for regID := 0; regID < n; regID++ {
		var cells []Coord
		for r := 0; r < n; r++ {
			for c := 0; c < n; c++ {
				if regions[r][c] == regID {
					cells = append(cells, Coord{Row: r, Col: c})
				}
			}
		}
		if len(cells) == 0 {
			return false
		}

		visited := make(map[Coord]bool, len(cells))
		queue := []Coord{cells[0]}
		visited[cells[0]] = true

		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				next := Coord{Row: cur.Row + d[0], Col: cur.Col + d[1]}
				if next.Row >= 0 && next.Row < n && next.Col >= 0 && next.Col < n {
					if regions[next.Row][next.Col] == regID && !visited[next] {
						visited[next] = true
						queue = append(queue, next)
					}
				}
			}
		}

		if len(visited) != len(cells) {
			return false
		}
	}

	return true
}

func TestSolverDetectsNonUniqueBoards(t *testing.T) {
	ambiguous := [][]int{
		{0, 0, 1, 1, 1},
		{0, 2, 2, 1, 1},
		{2, 2, 3, 3, 1},
		{2, 3, 3, 3, 4},
		{2, 3, 4, 4, 4},
	}
	if got := countSolutions(ambiguous, 2); got < 2 {
		t.Fatalf("expected ambiguous board to have >= 2 solutions, got %d", got)
	}
}

func TestAllEmbeddedLevelsValidAndUnique(t *testing.T) {
	levels, err := LoadAllLevels()
	if err != nil {
		t.Fatalf("failed to load embedded levels: %v", err)
	}
	if len(levels) == 0 {
		t.Fatal("expected at least one embedded level")
	}

	for i, lvl := range levels {
		expectedID := i + 1
		if lvl.ID != expectedID {
			t.Errorf("level index %d has ID %d, expected sequential ID %d", i, lvl.ID, expectedID)
		}
		if !allRegionsContiguous(lvl.Regions) {
			t.Errorf("level %d (%s) has disconnected region(s)", lvl.ID, lvl.Name)
		}
		solutions := countSolutions(lvl.Regions, 2)
		if solutions != 1 {
			t.Errorf("level %d (%s) has %d solutions; expected exactly 1 unique solution", lvl.ID, lvl.Name, solutions)
		}
	}
}