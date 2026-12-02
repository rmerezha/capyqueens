package board

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed all:levels
var levelsFS embed.FS

// Level defines the metadata and region layout for a single CapyQueens puzzle.
type Level struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Tier    string  `json:"tier"`
	Size    int     `json:"size"`
	Regions [][]int `json:"regions"`
}

// ParseLevel unmarshals a JSON-encoded level and validates its grid dimensions
// and region coverage.
func ParseLevel(data []byte) (*Level, error) {
	var lvl Level
	if err := json.Unmarshal(data, &lvl); err != nil {
		return nil, err
	}
	if err := validateLevelSchema(&lvl); err != nil {
		return nil, err
	}
	return &lvl, nil
}

// LoadAllLevels reads and parses all embedded JSON level definitions sorted by ID.
func LoadAllLevels() ([]*Level, error) {
	entries, err := fs.ReadDir(levelsFS, "levels")
	if err != nil {
		return nil, err
	}

	var levels []*Level
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := fs.ReadFile(levelsFS, path.Join("levels", entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}
		lvl, err := ParseLevel(raw)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", entry.Name(), err)
		}
		levels = append(levels, lvl)
	}

	sort.Slice(levels, func(i, j int) bool {
		return levels[i].ID < levels[j].ID
	})

	return levels, nil
}

// LoadLevel returns the embedded level matching the given numeric ID.
func LoadLevel(id int) (*Level, error) {
	levels, err := LoadAllLevels()
	if err != nil {
		return nil, err
	}
	for _, lvl := range levels {
		if lvl.ID == id {
			return lvl, nil
		}
	}
	return nil, fmt.Errorf("level %d not found", id)
}

func validateLevelSchema(lvl *Level) error {
	if lvl.Size <= 0 {
		return errors.New("level size must be positive")
	}
	if len(lvl.Regions) != lvl.Size {
		return errors.New("regions row count does not match size")
	}

	seen := make([]bool, lvl.Size)
	for r := 0; r < lvl.Size; r++ {
		if len(lvl.Regions[r]) != lvl.Size {
			return errors.New("regions column count does not match size")
		}
		for c := 0; c < lvl.Size; c++ {
			reg := lvl.Regions[r][c]
			if reg < 0 || reg >= lvl.Size {
				return errors.New("region id out of valid range")
			}
			seen[reg] = true
		}
	}

	for id, ok := range seen {
		if !ok {
			return fmt.Errorf("region %d has no cells", id)
		}
	}

	return nil
}