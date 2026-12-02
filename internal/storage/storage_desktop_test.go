//go:build !js

package storage

import (
	"os"
	"testing"
)

func isolateConfigDir(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HOME", tmp)
	t.Setenv("APPDATA", tmp)
}

func TestDesktopSaveAndLoadRoundTrip(t *testing.T) {
	isolateConfigDir(t)

	initial, err := Load()
	if err != nil {
		t.Fatalf("expected nil error when save file is absent, got %v", err)
	}
	if initial.LastLevel != 1 || len(initial.Completed) != 0 {
		t.Fatalf("unexpected initial progress: %+v", initial)
	}

	p := NewProgress()
	p.MarkCompleted(1, 20)
	p.MarkCompleted(2, 20)

	if err := Save(p); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if !loaded.IsCompleted(1) || !loaded.IsCompleted(2) || loaded.IsCompleted(3) {
		t.Fatalf("unexpected loaded completion flags: %+v", loaded.Completed)
	}
	if loaded.LastLevel != 3 {
		t.Fatalf("expected loaded LastLevel=3, got %d", loaded.LastLevel)
	}
}

func TestDesktopLoadNormalizesCorruptedOrIncompleteData(t *testing.T) {
	isolateConfigDir(t)

	if err := Save(Progress{}); err != nil {
		t.Fatalf("Save zero-value progress failed: %v", err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load normalized progress failed: %v", err)
	}
	if loaded.LastLevel != 1 || loaded.Completed == nil {
		t.Fatalf("expected normalized LastLevel=1 and non-nil map, got %+v", loaded)
	}

	path, err := storageFilePath()
	if err != nil {
		t.Fatalf("storageFilePath failed: %v", err)
	}
	if err := os.WriteFile(path, []byte("{invalid-json"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	fallback, err := Load()
	if err == nil {
		t.Fatal("expected error on corrupted JSON file")
	}
	if fallback.LastLevel != 1 {
		t.Fatalf("expected fallback LastLevel=1 on error, got %d", fallback.LastLevel)
	}
}