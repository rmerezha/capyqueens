package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/rmerezha/capyqueens/internal/board"
	"github.com/rmerezha/capyqueens/internal/storage"
)

// ScreenState identifies the active UI view in the game state machine.
type ScreenState uint8

const (
	ScreenTitle ScreenState = iota
	ScreenLevelSelect
	ScreenPlaying
	ScreenVictory
)

type pointerInput struct {
	x            int
	y            int
	pressed      bool
	justPressed  bool
	justReleased bool
	rightClick   bool
}

// App coordinates game state transitions, pointer/keyboard input handling,
// progress persistence, and frame rendering across all screens.
type App struct {
	screen   ScreenState
	levels   []*board.Level
	progress storage.Progress
	sprites  *SpriteSet

	currentIdx int
	current    *board.Board
	validation board.ValidationResult
	showRules  bool
	tick       int

	activeTouchID ebiten.TouchID
	hasTouch      bool

	dragging      bool
	dragStart     board.Coord
	dragOrigin    board.CellState
	dragMoved     bool
	dragEraseMode bool

	btnPlay      Button
	btnLevels    Button
	btnRulesHome Button

	btnBackTitle Button
	levelBtns    []Button

	btnMenu      Button
	btnRules     Button
	btnUndo      Button
	btnReset     Button
	btnCloseRule Button

	btnNextLevel Button
	btnVicLevels Button
}

// NewApp initializes the UI state machine, loads embedded levels and saved progress,
// and builds interactive widgets for all screens.
func NewApp() *App {
	levels, err := board.LoadAllLevels()
	if err != nil || len(levels) == 0 {
		levels = []*board.Level{fallbackLevel()}
	}

	prog, err := storage.Load()
	if err != nil {
		prog = storage.NewProgress()
	}

	app := &App{
		screen:   ScreenTitle,
		levels:   levels,
		progress: prog,
		sprites:  NewSpriteSet(),
		btnPlay: Button{
			X: 110, Y: 390, W: 260, H: 48,
			Label: "PLAY", Primary: true,
		},
		btnLevels: Button{
			X: 110, Y: 454, W: 260, H: 48,
			Label: "LEVELS",
		},
		btnRulesHome: Button{
			X: 110, Y: 518, W: 260, H: 44,
			Label: "HOW TO PLAY",
		},
		btnBackTitle: Button{
			X: 24, Y: 24, W: 92, H: 38,
			Label: "BACK",
		},
		btnMenu: Button{
			X: 24, Y: 22, W: 92, H: 38,
			Label: "LEVELS",
		},
		btnRules: Button{
			X: ScreenWidth - 66, Y: 22, W: 42, H: 38,
			Label: "?",
		},
		btnUndo: Button{
			X: 48, Y: 556, W: 176, H: 48,
			Label: "UNDO",
		},
		btnReset: Button{
			X: 256, Y: 556, W: 176, H: 48,
			Label: "RESET",
		},
		btnCloseRule: Button{
			X: 140, Y: 488, W: 200, H: 44,
			Label: "GOT IT", Primary: true,
		},
		btnNextLevel: Button{
			X: 90, Y: 552, W: 184, H: 50,
			Label: "NEXT LEVEL", Primary: true,
		},
		btnVicLevels: Button{
			X: 288, Y: 552, W: 102, H: 50,
			Label: "LIST",
		},
	}

	app.buildLevelButtons()
	return app
}

func (a *App) buildLevelButtons() {
	a.levelBtns = make([]Button, len(a.levels))
	cols := 4
	btnW := 86
	btnH := 74
	gapX := 16
	gapY := 16
	totalW := cols*btnW + (cols-1)*gapX
	startX := (ScreenWidth - totalW) / 2
	startY := 96

	for i := range a.levels {
		r := i / cols
		c := i % cols
		a.levelBtns[i] = Button{
			X:     startX + c*(btnW+gapX),
			Y:     startY + r*(btnH+gapY),
			W:     btnW,
			H:     btnH,
			Label: fmt.Sprintf("%d", a.levels[i].ID),
		}
	}
}

func (a *App) startLevelByIndex(idx int) {
	if idx < 0 || idx >= len(a.levels) {
		idx = 0
	}
	b, err := board.NewBoard(a.levels[idx])
	if err != nil {
		return
	}
	a.currentIdx = idx
	a.current = b
	a.validation = b.Validate()
	a.dragging = false
	a.showRules = false
	a.screen = ScreenPlaying
}

func (a *App) startLevelByID(id int) {
	for i, lvl := range a.levels {
		if lvl.ID == id {
			a.startLevelByIndex(i)
			return
		}
	}
	a.startLevelByIndex(0)
}

func (a *App) pollInput() pointerInput {
	var in pointerInput

	if !a.hasTouch {
		ids := inpututil.AppendJustPressedTouchIDs(nil)
		if len(ids) > 0 {
			a.hasTouch = true
			a.activeTouchID = ids[0]
			tx, ty := ebiten.TouchPosition(a.activeTouchID)
			in.x = tx
			in.y = ty
			in.pressed = true
			in.justPressed = true
			return in
		}
	} else {
		if inpututil.IsTouchJustReleased(a.activeTouchID) {
			tx, ty := ebiten.TouchPosition(a.activeTouchID)
			a.hasTouch = false
			in.x = tx
			in.y = ty
			in.justReleased = true
			return in
		}
		tx, ty := ebiten.TouchPosition(a.activeTouchID)
		in.x = tx
		in.y = ty
		in.pressed = true
		return in
	}

	in.x, in.y = ebiten.CursorPosition()
	in.pressed = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	in.justPressed = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	in.justReleased = inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)
	in.rightClick = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	return in
}

// Update advances the animation tick and delegates input handling to the active screen.
func (a *App) Update() error {
	a.tick++
	in := a.pollInput()

	if a.showRules {
		if a.btnCloseRule.Update(in.x, in.y, in.pressed, in.justReleased) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.showRules = false
		}
		return nil
	}

	switch a.screen {
	case ScreenTitle:
		a.updateTitle(in)
	case ScreenLevelSelect:
		a.updateLevelSelect(in)
	case ScreenPlaying:
		a.updatePlaying(in)
	case ScreenVictory:
		a.updateVictory(in)
	}

	return nil
}

func (a *App) updateTitle(in pointerInput) {
	if a.btnPlay.Update(in.x, in.y, in.pressed, in.justReleased) {
		targetID := a.progress.MaxUnlocked(len(a.levels))
		a.startLevelByID(targetID)
	}
	if a.btnLevels.Update(in.x, in.y, in.pressed, in.justReleased) {
		a.screen = ScreenLevelSelect
	}
	if a.btnRulesHome.Update(in.x, in.y, in.pressed, in.justReleased) {
		a.showRules = true
	}
}

func (a *App) updateLevelSelect(in pointerInput) {
	if a.btnBackTitle.Update(in.x, in.y, in.pressed, in.justReleased) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.screen = ScreenTitle
		return
	}

	maxUnlocked := a.progress.MaxUnlocked(len(a.levels))
	for i := range a.levelBtns {
		lvl := a.levels[i]
		a.levelBtns[i].Disabled = lvl.ID > maxUnlocked
		if a.levelBtns[i].Update(in.x, in.y, in.pressed, in.justReleased) {
			a.startLevelByIndex(i)
			return
		}
	}
}

func (a *App) updatePlaying(in pointerInput) {
	if a.current == nil {
		a.screen = ScreenTitle
		return
	}

	if a.btnMenu.Update(in.x, in.y, in.pressed, in.justReleased) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.dragging = false
		a.current.EndBatch()
		a.screen = ScreenLevelSelect
		return
	}

	if a.btnRules.Update(in.x, in.y, in.pressed, in.justReleased) {
		a.dragging = false
		a.current.EndBatch()
		a.showRules = true
		return
	}

	a.btnUndo.Disabled = !a.current.CanUndo()
	if a.btnUndo.Update(in.x, in.y, in.pressed, in.justReleased) || inpututil.IsKeyJustPressed(ebiten.KeyZ) {
		if a.current.Undo() {
			a.validation = a.current.Validate()
		}
		return
	}

	if a.btnReset.Update(in.x, in.y, in.pressed, in.justReleased) || inpututil.IsKeyJustPressed(ebiten.KeyR) {
		if a.current.Reset() {
			a.validation = a.current.Validate()
		}
		return
	}

	layout := ComputeBoardLayout(a.current.Size)

	if in.rightClick {
		if r, c, ok := layout.CellAt(in.x, in.y, a.current.Size); ok {
			if a.current.ToggleCross(r, c) {
				a.checkBoardState()
			}
		}
		return
	}

	if in.justPressed {
		if r, c, ok := layout.CellAt(in.x, in.y, a.current.Size); ok {
			a.dragging = true
			a.dragStart = board.Coord{Row: r, Col: c}
			a.dragOrigin = a.current.State(r, c)
			a.dragMoved = false
			a.dragEraseMode = a.dragOrigin == board.StateCross

			a.current.BeginBatch()
			a.current.CycleCell(r, c)
		}
	} else if a.dragging && in.pressed {
		if r, c, ok := layout.CellAt(in.x, in.y, a.current.Size); ok {
			if r != a.dragStart.Row || c != a.dragStart.Col {
				if !a.dragMoved {
					a.dragMoved = true
					if a.dragEraseMode {
						a.current.SetCell(a.dragStart.Row, a.dragStart.Col, board.StateEmpty)
					} else {
						a.current.SetCell(a.dragStart.Row, a.dragStart.Col, board.StateCross)
					}
				}
				if a.dragEraseMode {
					if a.current.State(r, c) == board.StateCross {
						a.current.SetCell(r, c, board.StateEmpty)
					}
				} else {
					if a.current.State(r, c) == board.StateEmpty {
						a.current.SetCell(r, c, board.StateCross)
					}
				}
			}
		}
	} else if a.dragging && in.justReleased {
		a.dragging = false
		a.current.EndBatch()
		a.checkBoardState()
	}
}

func (a *App) checkBoardState() {
	a.validation = a.current.Validate()
	if a.validation.Solved {
		lvl := a.levels[a.currentIdx]
		a.progress.MarkCompleted(lvl.ID, len(a.levels))
		_ = storage.Save(a.progress)
		a.screen = ScreenVictory
	}
}

func (a *App) updateVictory(in pointerInput) {
	if a.btnNextLevel.Update(in.x, in.y, in.pressed, in.justReleased) {
		nextIdx := a.currentIdx + 1
		if nextIdx >= len(a.levels) {
			a.screen = ScreenLevelSelect
			return
		}
		a.startLevelByIndex(nextIdx)
		return
	}
	if a.btnVicLevels.Update(in.x, in.y, in.pressed, in.justReleased) {
		a.screen = ScreenLevelSelect
	}
}

// Draw renders the active screen and any modal overlay onto dst.
func (a *App) Draw(dst *ebiten.Image) {
	dst.Fill(ColorBg)
	in := a.pollInput()

	switch a.screen {
	case ScreenTitle:
		a.drawTitle(dst, in)
	case ScreenLevelSelect:
		a.drawLevelSelect(dst, in)
	case ScreenPlaying:
		a.drawPlaying(dst, in)
	case ScreenVictory:
		a.drawVictory(dst, in)
	}

	if a.showRules {
		DrawRulesModal(dst, a.sprites, &a.btnCloseRule, in.x, in.y, in.pressed)
	}
}

func (a *App) drawTitle(dst *ebiten.Image, in pointerInput) {
	vector.DrawFilledRect(dst, 24, 24, ScreenWidth-48, ScreenHeight-48, ColorWoodLight, false)
	vector.DrawFilledRect(dst, 28, 28, ScreenWidth-56, ScreenHeight-56, ColorCardBg, false)

	drawTextCentered(dst, "CAPYQUEENS", ScreenWidth/2, 108, 3.6, ColorWoodDark)
	drawTextCentered(dst, "ROYAL ONSEN PUZZLE", ScreenWidth/2, 148, 1.7, ColorTextMuted)

	poolX := float32(130)
	poolY := float32(196)
	poolW := float32(220)
	poolH := float32(146)
	vector.DrawFilledRect(dst, poolX, poolY, poolW, poolH, ColorBorder, false)
	vector.DrawFilledRect(dst, poolX+6, poolY+6, poolW-12, poolH-12, ColorOnsenWater, false)

	spr := a.sprites.CapyIdle1
	if (a.tick/35)%2 == 1 {
		spr = a.sprites.CapyIdle2
	}
	drawCenteredSprite(dst, spr, poolX+44, poolY+10, 128, 0.95)
	drawCenteredSprite(dst, a.sprites.Yuzu, poolX+22, poolY+68, 46, 0.9)

	a.btnPlay.Draw(dst, in.x, in.y, in.pressed)
	a.btnLevels.Draw(dst, in.x, in.y, in.pressed)
	a.btnRulesHome.Draw(dst, in.x, in.y, in.pressed)

	solvedCount := len(a.progress.Completed)
	status := fmt.Sprintf("SOLVED: %d / %d", solvedCount, len(a.levels))
	drawTextCentered(dst, status, ScreenWidth/2, 592, 1.5, ColorTextMuted)
}

func (a *App) drawLevelSelect(dst *ebiten.Image, in pointerInput) {
	a.btnBackTitle.Draw(dst, in.x, in.y, in.pressed)
	drawTextCentered(dst, "SELECT LEVEL", ScreenWidth/2+32, 43, 2.2, ColorWoodDark)

	for i := range a.levelBtns {
		btn := &a.levelBtns[i]
		btn.Draw(dst, in.x, in.y, in.pressed)

		lvl := a.levels[i]
		sizeTag := fmt.Sprintf("%dx%d", lvl.Size, lvl.Size)
		tagColor := ColorTextDark
		if btn.Disabled {
			tagColor = ColorTextMuted
		}
		drawTextCentered(dst, sizeTag, float64(btn.X+btn.W/2), float64(btn.Y+btn.H-14), 1.2, tagColor)

		if a.progress.IsCompleted(lvl.ID) {
			drawCenteredSprite(dst, a.sprites.Crown, float32(btn.X+btn.W-26), float32(btn.Y+2), 24, 0.95)
		}
	}
}

func (a *App) drawPlaying(dst *ebiten.Image, in pointerInput) {
	if a.current == nil {
		return
	}

	a.btnMenu.Draw(dst, in.x, in.y, in.pressed)
	a.btnRules.Draw(dst, in.x, in.y, in.pressed)

	lvl := a.levels[a.currentIdx]
	header := fmt.Sprintf("LEVEL %d  (%dx%d)", lvl.ID, lvl.Size, lvl.Size)
	drawTextCentered(dst, header, ScreenWidth/2, 41, 2.0, ColorWoodDark)

	sub := fmt.Sprintf("CAPYS: %d / %d", a.current.QueenCount(), a.current.Size)
	subColor := ColorTextMuted
	if len(a.validation.Conflicts) > 0 {
		sub = "CONFLICT DETECTED!"
		subColor = color.RGBA{R: 0xC8, G: 0x2E, B: 0x2E, A: 0xFF}
	}
	drawTextCentered(dst, sub, ScreenWidth/2, 82, 1.6, subColor)

	DrawBoard(dst, a.current, a.validation, a.sprites, a.tick)

	a.btnUndo.Draw(dst, in.x, in.y, in.pressed)
	a.btnReset.Draw(dst, in.x, in.y, in.pressed)
}

func (a *App) drawVictory(dst *ebiten.Image, in pointerInput) {
	if a.current == nil {
		return
	}

	lvl := a.levels[a.currentIdx]
	header := fmt.Sprintf("LEVEL %d  (%dx%d)", lvl.ID, lvl.Size, lvl.Size)
	drawTextCentered(dst, header, ScreenWidth/2, 41, 2.0, ColorWoodDark)
	drawTextCentered(dst, "ZEN SANCTUARY COMPLETE!", ScreenWidth/2, 82, 1.6, ColorWoodMid)

	DrawBoard(dst, a.current, a.validation, a.sprites, a.tick)

	floatOffset := float32((a.tick / 8) % 10)
	drawCenteredSprite(dst, a.sprites.Yuzu, 38, 120-floatOffset, 32, 0.9)
	drawCenteredSprite(dst, a.sprites.Yuzu, ScreenWidth-70, 130+floatOffset, 32, 0.9)

	a.btnNextLevel.Draw(dst, in.x, in.y, in.pressed)
	a.btnVicLevels.Draw(dst, in.x, in.y, in.pressed)
}

func fallbackLevel() *board.Level {
	return &board.Level{
		ID:   1,
		Name: "Shallow Springs",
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