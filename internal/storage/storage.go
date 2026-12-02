// Package storage provides cross-platform persistence for player level progression,
// using browser localStorage under WebAssembly and a local JSON file on desktop builds.
package storage

import "encoding/json"

const storageKey = "capyqueens_progress_v1"

// Progress tracks completed level identifiers and the player's latest unlocked stage.
type Progress struct {
	Completed map[int]bool `json:"completed"`
	LastLevel int          `json:"last_level"`
}

// NewProgress returns an initialized Progress state starting at level 1.
func NewProgress() Progress {
	return Progress{
		Completed: make(map[int]bool),
		LastLevel: 1,
	}
}

// IsCompleted reports whether the level with the given ID has been solved.
func (p *Progress) IsCompleted(levelID int) bool {
	if p.Completed == nil {
		return false
	}
	return p.Completed[levelID]
}

// MarkCompleted records levelID as solved and advances LastLevel up to totalLevels.
func (p *Progress) MarkCompleted(levelID int, totalLevels int) {
	if p.Completed == nil {
		p.Completed = make(map[int]bool)
	}
	p.Completed[levelID] = true

	next := levelID + 1
	if totalLevels > 0 && next > totalLevels {
		next = totalLevels
	}
	if next > p.LastLevel {
		p.LastLevel = next
	}
}

// MaxUnlocked returns the highest level ID currently accessible to the player,
// clamped to totalLevels when totalLevels is positive.
func (p *Progress) MaxUnlocked(totalLevels int) int {
	maxID := 1
	for id, done := range p.Completed {
		if done && id+1 > maxID {
			maxID = id + 1
		}
	}
	if p.LastLevel > maxID {
		maxID = p.LastLevel
	}
	if totalLevels > 0 && maxID > totalLevels {
		maxID = totalLevels
	}
	return maxID
}

// Load retrieves and unmarshals saved player progress from the platform backend.
// If no save data exists yet, a default Progress starting at level 1 is returned.
func Load() (Progress, error) {
	raw, err := loadRaw()
	if err != nil {
		return NewProgress(), err
	}
	if len(raw) == 0 {
		return NewProgress(), nil
	}

	var p Progress
	if err := json.Unmarshal(raw, &p); err != nil {
		return NewProgress(), err
	}
	if p.Completed == nil {
		p.Completed = make(map[int]bool)
	}
	if p.LastLevel < 1 {
		p.LastLevel = 1
	}
	return p, nil
}

// Save serializes and persists the player's progress to the platform backend.
func Save(p Progress) error {
	if p.Completed == nil {
		p.Completed = make(map[int]bool)
	}
	if p.LastLevel < 1 {
		p.LastLevel = 1
	}

	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return saveRaw(raw)
}