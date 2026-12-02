package ui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/rmerezha/capyqueens/internal/board"
)

func isolateStorage(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HOME", tmp)
	t.Setenv("APPDATA", tmp)
}

func newTestCanvas() *ebiten.Image {
	return ebiten.NewImage(ScreenWidth, ScreenHeight)
}

func cellCenter(layout BoardLayout, row, col int) (int, int) {
	x := layout.OriginX + col*layout.CellSize + layout.CellSize/2
	y := layout.OriginY + row*layout.CellSize + layout.CellSize/2
	return x, y
}

func TestThemeAndSprites(t *testing.T) {
	if got := RegionColor(-1); got != ColorCardBg {
		t.Fatalf("expected ColorCardBg for negative region id, got %+v", got)
	}
	if got := RegionColor(0); got != RegionColors[0] {
		t.Fatalf("expected RegionColors[0], got %+v", got)
	}
	if got := RegionColor(len(RegionColors)); got != RegionColors[0] {
		t.Fatalf("expected RegionColor to wrap around palette, got %+v", got)
	}

	if got := clampSub(10, 20); got != 0 {
		t.Fatalf("expected clampSub underflow to return 0, got %d", got)
	}
	if got := clampSub(50, 14); got != 36 {
		t.Fatalf("expected clampSub(50, 14)=36, got %d", got)
	}

	sprites := NewSpriteSet()
	if sprites.CapyIdle1 == nil || sprites.CapyIdle2 == nil || sprites.CapyConflict == nil || sprites.CapyVictory == nil {
		t.Fatal("expected all capybara sprite variants to be initialized")
	}
	if sprites.Cross == nil || sprites.Crown == nil || sprites.Yuzu == nil {
		t.Fatal("expected icon sprites to be initialized")
	}
	if sprites.CapyIdle1.Bounds().Dx() != 24 || sprites.Cross.Bounds().Dx() != 16 {
		t.Fatal("unexpected sprite dimensions")
	}
}

func TestBoardLayoutAndCellAt(t *testing.T) {
	fallback := ComputeBoardLayout(0)
	five := ComputeBoardLayout(5)
	if fallback != five {
		t.Fatalf("expected gridSize <= 0 to default to 5x5 layout, got %+v vs %+v", fallback, five)
	}

	for _, size := range []int{5, 6, 7, 8, 9} {
		layout := ComputeBoardLayout(size)
		if layout.TotalW != layout.CellSize*size || layout.TotalH != layout.CellSize*size {
			t.Fatalf("size %d: inconsistent total dimensions %+v", size, layout)
		}

		if _, _, ok := layout.CellAt(layout.OriginX-1, layout.OriginY, size); ok {
			t.Fatalf("size %d: expected out-of-bounds left", size)
		}
		if _, _, ok := layout.CellAt(layout.OriginX+layout.TotalW, layout.OriginY, size); ok {
			t.Fatalf("size %d: expected out-of-bounds right", size)
		}
		if _, _, ok := layout.CellAt(layout.OriginX, layout.OriginY, 0); ok {
			t.Fatalf("size %d: expected false when gridSize is 0", size)
		}

		r0, c0, ok := layout.CellAt(layout.OriginX, layout.OriginY, size)
		if !ok || r0 != 0 || c0 != 0 {
			t.Fatalf("size %d: expected (0,0) at top-left, got (%d,%d,ok=%v)", size, r0, c0, ok)
		}

		lastX := layout.OriginX + layout.TotalW - 1
		lastY := layout.OriginY + layout.TotalH - 1
		rLast, cLast, ok := layout.CellAt(lastX, lastY, size)
		if !ok || rLast != size-1 || cLast != size-1 {
			t.Fatalf("size %d: expected (%d,%d) at bottom-right, got (%d,%d,ok=%v)", size, size-1, size-1, rLast, cLast, ok)
		}
	}
}

func TestButtonStatesAndDraw(t *testing.T) {
	canvas := newTestCanvas()
	btn := Button{X: 100, Y: 200, W: 80, H: 40, Label: "TEST", Primary: true}

	if !btn.Contains(100, 200) || !btn.Contains(179, 239) {
		t.Fatal("expected inclusive top-left and inside bottom-right bounds")
	}
	if btn.Contains(180, 200) || btn.Contains(100, 240) || btn.Contains(99, 200) {
		t.Fatal("expected exclusive right/bottom and outside bounds")
	}

	if btn.Update(120, 210, true, false) {
		t.Fatal("button should not trigger while still pressed")
	}
	if btn.Update(50, 50, false, true) {
		t.Fatal("button should not trigger when released outside bounds")
	}
	if !btn.Update(120, 210, false, true) {
		t.Fatal("button should trigger when released inside bounds")
	}

	// Render normal, hovered, pressed, and disabled visual states.
	btn.Draw(canvas, 0, 0, false)
	btn.Draw(canvas, 120, 210, false)
	btn.Draw(canvas, 120, 210, true)

	btn.Disabled = true
	btn.Primary = false
	btn.Draw(canvas, 120, 210, false)
	if btn.Update(120, 210, false, true) {
		t.Fatal("disabled button must not trigger")
	}
}

func TestDrawBoardAndRulesModal(t *testing.T) {
	canvas := newTestCanvas()
	sprites := NewSpriteSet()

	// Nil board and nil sprite safety.
	DrawBoard(canvas, nil, board.ValidationResult{}, sprites, 0)
	drawCenteredSprite(canvas, nil, 0, 0, 32, 0.8)

	b, err := board.NewBoard(fallbackLevel())
	if err != nil {
		t.Fatalf("unexpected error creating board: %v", err)
	}

	// Place cross and conflicting queens to exercise all sprite branches.
	b.SetCell(0, 1, board.StateCross)
	b.SetCell(0, 0, board.StateQueen)
	b.SetCell(0, 2, board.StateQueen)
	conflictVal := b.Validate()

	DrawBoard(canvas, b, conflictVal, sprites, 0)

	// Clear conflict to exercise Idle1 (tick=0) and Idle2 (tick=30).
	b.SetCell(0, 2, board.StateEmpty)
	idleVal := b.Validate()
	DrawBoard(canvas, b, idleVal, sprites, 0)
	DrawBoard(canvas, b, idleVal, sprites, 30)

	// Solve board to exercise CapyVictory sprite branch.
	b.SetCell(1, 3, board.StateQueen)
	b.SetCell(2, 1, board.StateQueen)
	b.SetCell(3, 4, board.StateQueen)
	b.SetCell(4, 2, board.StateQueen)
	solvedVal := b.Validate()
	if !solvedVal.Solved {
		t.Fatal("expected board to be solved")
	}
	DrawBoard(canvas, b, solvedVal, sprites, 60)

	closeBtn := Button{X: 140, Y: 488, W: 200, H: 44, Label: "GOT IT", Primary: true}
	DrawRulesModal(canvas, sprites, &closeBtn, 150, 500, false)
}

func TestAppNavigationAndScreenRendering(t *testing.T) {
	isolateStorage(t)
	canvas := newTestCanvas()
	app := NewApp()

	if app.screen != ScreenTitle {
		t.Fatalf("expected initial ScreenTitle, got %v", app.screen)
	}

	// Run Update and Draw on Title screen (both idle frames).
	if err := app.Update(); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	app.Draw(canvas)
	app.tick = 35
	app.Draw(canvas)

	// Open and render Rules modal from Title screen.
	app.updateTitle(pointerInput{
		x:            app.btnRulesHome.X + 10,
		y:            app.btnRulesHome.Y + 10,
		justReleased: true,
	})
	if !app.showRules {
		t.Fatal("expected rules modal to open from title screen")
	}
	app.Draw(canvas)
	_ = app.Update()

	// Close Rules modal via button click.
	app.showRules = false

	// Navigate to Level Select and back to Title.
	app.updateTitle(pointerInput{
		x:            app.btnLevels.X + 10,
		y:            app.btnLevels.Y + 10,
		justReleased: true,
	})
	if app.screen != ScreenLevelSelect {
		t.Fatalf("expected ScreenLevelSelect, got %v", app.screen)
	}
	app.Draw(canvas)

	app.updateLevelSelect(pointerInput{
		x:            app.btnBackTitle.X + 5,
		y:            app.btnBackTitle.Y + 5,
		justReleased: true,
	})
	if app.screen != ScreenTitle {
		t.Fatalf("expected return to ScreenTitle, got %v", app.screen)
	}

	// Click Play on Title screen to jump straight to unlocked level.
	app.updateTitle(pointerInput{
		x:            app.btnPlay.X + 10,
		y:            app.btnPlay.Y + 10,
		justReleased: true,
	})
	if app.screen != ScreenPlaying || app.current == nil {
		t.Fatalf("expected ScreenPlaying after Play click, got %v", app.screen)
	}

	// Guard checks for level index/ID fallbacks and nil board handling.
	app.startLevelByIndex(-1)
	if app.currentIdx != 0 {
		t.Fatalf("expected negative index to clamp to 0, got %d", app.currentIdx)
	}
	app.startLevelByID(99999)
	if app.currentIdx != 0 {
		t.Fatalf("expected unknown level ID to fallback to index 0, got %d", app.currentIdx)
	}

	savedBoard := app.current
	app.current = nil
	app.drawPlaying(canvas, pointerInput{})
	app.drawVictory(canvas, pointerInput{})
	app.updatePlaying(pointerInput{})
	if app.screen != ScreenTitle {
		t.Fatalf("expected nil board in updatePlaying to return to ScreenTitle, got %v", app.screen)
	}
	app.current = savedBoard
}

func TestAppPlayingInteractionsAndVictoryFlow(t *testing.T) {
	isolateStorage(t)
	canvas := newTestCanvas()
	app := NewApp()

	// Ensure at least two levels exist to test Next Level progression and end-of-campaign return.
	lvl1 := fallbackLevel()
	lvl2 := fallbackLevel()
	lvl2.ID = 2
	app.levels = []*board.Level{lvl1, lvl2}
	app.buildLevelButtons()

	app.screen = ScreenLevelSelect
	app.updateLevelSelect(pointerInput{
		x:            app.levelBtns[0].X + 10,
		y:            app.levelBtns[0].Y + 10,
		justReleased: true,
	})
	if app.screen != ScreenPlaying {
		t.Fatalf("expected ScreenPlaying, got %v", app.screen)
	}

	layout := ComputeBoardLayout(app.current.Size)
	c0x, c0y := cellCenter(layout, 0, 0)
	c1x, c1y := cellCenter(layout, 0, 1)
	c2x, c2y := cellCenter(layout, 0, 2)

	// 1. Single left click cycles Empty -> Cross, then Undo reverts.
	app.updatePlaying(pointerInput{x: c0x, y: c0y, justPressed: true, pressed: true})
	app.updatePlaying(pointerInput{x: c0x, y: c0y, justReleased: true})
	if app.current.State(0, 0) != board.StateCross {
		t.Fatalf("expected StateCross after click, got %v", app.current.State(0, 0))
	}

	app.updatePlaying(pointerInput{
		x:            app.btnUndo.X + 10,
		y:            app.btnUndo.Y + 10,
		justReleased: true,
	})
	if app.current.State(0, 0) != board.StateEmpty {
		t.Fatalf("expected StateEmpty after Undo, got %v", app.current.State(0, 0))
	}

	// 2. Drag-paint crosses across (0,0), (0,1), (0,2), then Undo as one batch.
	app.updatePlaying(pointerInput{x: c0x, y: c0y, justPressed: true, pressed: true})
	app.updatePlaying(pointerInput{x: c1x, y: c1y, pressed: true})
	app.updatePlaying(pointerInput{x: c2x, y: c2y, pressed: true})
	app.updatePlaying(pointerInput{x: c2x, y: c2y, justReleased: true})

	for col := 0; col < 3; col++ {
		if app.current.State(0, col) != board.StateCross {
			t.Fatalf("expected (0,%d) to be StateCross after drag-paint, got %v", col, app.current.State(0, col))
		}
	}

	// 3. Drag-erase starting on existing StateCross clears (0,0) and (0,1).
	app.updatePlaying(pointerInput{x: c0x, y: c0y, justPressed: true, pressed: true})
	app.updatePlaying(pointerInput{x: c1x, y: c1y, pressed: true})
	app.updatePlaying(pointerInput{x: c1x, y: c1y, justReleased: true})

	if app.current.State(0, 0) != board.StateEmpty || app.current.State(0, 1) != board.StateEmpty {
		t.Fatal("expected drag-erase to clear crossed cells back to StateEmpty")
	}

	// 4. Right click toggles cross and Reset clears board.
	app.updatePlaying(pointerInput{x: c0x, y: c0y, rightClick: true})
	if app.current.State(0, 0) != board.StateCross {
		t.Fatal("expected right click to set StateCross")
	}
	app.updatePlaying(pointerInput{
		x:            app.btnReset.X + 10,
		y:            app.btnReset.Y + 10,
		justReleased: true,
	})
	if app.current.State(0, 0) != board.StateEmpty {
		t.Fatal("expected Reset button to clear board")
	}

	// 5. Open rules modal from playing screen and render conflict state.
	app.current.SetCell(0, 0, board.StateQueen)
	app.current.SetCell(0, 2, board.StateQueen)
	app.validation = app.current.Validate()
	app.Draw(canvas)

	app.updatePlaying(pointerInput{
		x:            app.btnRules.X + 5,
		y:            app.btnRules.Y + 5,
		justReleased: true,
	})
	if !app.showRules {
		t.Fatal("expected rules modal to open from playing screen")
	}
	app.showRules = false

	// 6. Solve level 1 -> ScreenVictory -> Next Level -> Solve level 2 -> Victory -> List.
	app.current.Reset()
	app.current.SetCell(0, 0, board.StateQueen)
	app.current.SetCell(1, 3, board.StateQueen)
	app.current.SetCell(2, 1, board.StateQueen)
	app.current.SetCell(3, 4, board.StateQueen)
	app.current.SetCell(4, 2, board.StateQueen)
	app.checkBoardState()

	if app.screen != ScreenVictory {
		t.Fatalf("expected ScreenVictory, got %v", app.screen)
	}
	app.Draw(canvas)

	// Advance to level 2.
	app.updateVictory(pointerInput{
		x:            app.btnNextLevel.X + 10,
		y:            app.btnNextLevel.Y + 10,
		justReleased: true,
	})
	if app.screen != ScreenPlaying || app.currentIdx != 1 {
		t.Fatalf("expected advance to level index 1, got screen=%v idx=%d", app.screen, app.currentIdx)
	}

	// Solve level 2 (final level) and click Next Level -> returns to Level Select.
	app.current.SetCell(0, 0, board.StateQueen)
	app.current.SetCell(1, 3, board.StateQueen)
	app.current.SetCell(2, 1, board.StateQueen)
	app.current.SetCell(3, 4, board.StateQueen)
	app.current.SetCell(4, 2, board.StateQueen)
	app.checkBoardState()

	app.updateVictory(pointerInput{
		x:            app.btnNextLevel.X + 10,
		y:            app.btnNextLevel.Y + 10,
		justReleased: true,
	})
	if app.screen != ScreenLevelSelect {
		t.Fatalf("expected Next Level on final stage to return to ScreenLevelSelect, got %v", app.screen)
	}

	// Test Victory List button directly.
	app.screen = ScreenVictory
	app.updateVictory(pointerInput{
		x:            app.btnVicLevels.X + 10,
		y:            app.btnVicLevels.Y + 10,
		justReleased: true,
	})
	if app.screen != ScreenLevelSelect {
		t.Fatalf("expected List button on victory screen to open ScreenLevelSelect, got %v", app.screen)
	}

	// Test Menu button from Playing screen.
	app.startLevelByIndex(0)
	app.updatePlaying(pointerInput{
		x:            app.btnMenu.X + 10,
		y:            app.btnMenu.Y + 10,
		justReleased: true,
	})
	if app.screen != ScreenLevelSelect {
		t.Fatalf("expected Levels button in playing screen to open ScreenLevelSelect, got %v", app.screen)
	}
}