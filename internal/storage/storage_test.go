package storage

import "testing"

func TestNewProgressAndZeroValueSafety(t *testing.T) {
	p := NewProgress()
	if p.LastLevel != 1 {
		t.Fatalf("expected initial LastLevel=1, got %d", p.LastLevel)
	}
	if p.Completed == nil {
		t.Fatal("expected initialized Completed map")
	}
	if p.IsCompleted(1) {
		t.Fatal("expected level 1 to be incomplete initially")
	}

	var zero Progress
	if zero.IsCompleted(1) {
		t.Fatal("zero-value Progress should report false for IsCompleted")
	}
	if got := zero.MaxUnlocked(10); got != 1 {
		t.Fatalf("expected MaxUnlocked=1 for zero-value Progress, got %d", got)
	}

	zero.MarkCompleted(1, 10)
	if !zero.IsCompleted(1) || zero.LastLevel != 2 {
		t.Fatalf("expected level 1 completed and LastLevel=2, got completed=%v last=%d", zero.IsCompleted(1), zero.LastLevel)
	}
}

func TestMarkCompletedAndMaxUnlocked(t *testing.T) {
	p := NewProgress()

	p.MarkCompleted(1, 5)
	if !p.IsCompleted(1) || p.LastLevel != 2 {
		t.Fatalf("after level 1: completed=%v last=%d", p.IsCompleted(1), p.LastLevel)
	}
	if got := p.MaxUnlocked(5); got != 2 {
		t.Fatalf("expected MaxUnlocked=2, got %d", got)
	}

	p.MarkCompleted(3, 5)
	if got := p.MaxUnlocked(5); got != 4 {
		t.Fatalf("expected MaxUnlocked=4 after completing level 3, got %d", got)
	}

	p.MarkCompleted(1, 5)
	if p.LastLevel != 4 {
		t.Fatalf("re-completing earlier level should not regress LastLevel, got %d", p.LastLevel)
	}

	p.MarkCompleted(5, 5)
	if p.LastLevel != 5 {
		t.Fatalf("expected LastLevel clamped to totalLevels=5, got %d", p.LastLevel)
	}
	if got := p.MaxUnlocked(5); got != 5 {
		t.Fatalf("expected MaxUnlocked clamped to totalLevels=5, got %d", got)
	}
}