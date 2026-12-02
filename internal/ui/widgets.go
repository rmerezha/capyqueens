package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Button represents a tactile pixel-art wooden UI button with hover, pressed,
// and disabled visual states.
type Button struct {
	X        int
	Y        int
	W        int
	H        int
	Label    string
	Disabled bool
	Primary  bool
}

// Contains reports whether canvas point (px, py) lies inside the button rectangle.
func (btn *Button) Contains(px, py int) bool {
	return px >= btn.X && px < btn.X+btn.W && py >= btn.Y && py < btn.Y+btn.H
}

// Update processes pointer release activation and returns true when the button is clicked.
func (btn *Button) Update(px, py int, pressed, justReleased bool) bool {
	if btn.Disabled {
		return false
	}
	if justReleased && btn.Contains(px, py) {
		return true
	}
	return false
}

// Draw renders the button onto dst using its current hover, pressed, or disabled state.
func (btn *Button) Draw(dst *ebiten.Image, px, py int, pressed bool) {
	x := float32(btn.X)
	y := float32(btn.Y)
	w := float32(btn.W)
	h := float32(btn.H)

	hovered := !btn.Disabled && btn.Contains(px, py)
	isDown := hovered && pressed

	bg := ColorWoodLight
	txtColor := ColorTextDark
	if btn.Primary {
		bg = ColorAccent
	}
	if btn.Disabled {
		bg = ColorDisabled
		txtColor = ColorTextMuted
	} else if isDown {
		bg = ColorWoodPressed
	} else if hovered {
		bg = ColorWoodHover
	}

	vector.DrawFilledRect(dst, x, y+3, w, h, ColorBorder, false)

	offsetY := float32(0)
	if isDown {
		offsetY = 2
	}

	vector.DrawFilledRect(dst, x, y+offsetY, w, h, ColorBorder, false)
	vector.DrawFilledRect(dst, x+2, y+2+offsetY, w-4, h-4, bg, false)

	drawTextCentered(dst, btn.Label, float64(btn.X+btn.W/2), float64(btn.Y+btn.H/2)+float64(offsetY), 2, txtColor)
}

func drawTextCentered(dst *ebiten.Image, str string, cx, cy, scale float64, clr color.Color) {
	w, h := text.Measure(str, pixelFontFace, 0)
	op := &text.DrawOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(cx-(w*scale)/2, cy-(h*scale)/2)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, str, pixelFontFace, op)
}

func drawTextLeft(dst *ebiten.Image, str string, x, y, scale float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, str, pixelFontFace, op)
}

// DrawRulesModal renders the "How to Play" overlay card with the four placement rules
// and an illustrative 3×3 exclusion mini-diagram.
func DrawRulesModal(dst *ebiten.Image, sprites *SpriteSet, closeBtn *Button, px, py int, pressed bool) {
	vector.DrawFilledRect(dst, 0, 0, ScreenWidth, ScreenHeight, ColorOverlay, false)

	cardX := float32(34)
	cardY := float32(84)
	cardW := float32(ScreenWidth - 68)
	cardH := float32(472)

	vector.DrawFilledRect(dst, cardX, cardY, cardW, cardH, ColorBorder, false)
	vector.DrawFilledRect(dst, cardX+4, cardY+4, cardW-8, cardH-8, ColorCardBg, false)

	drawTextCentered(dst, "HOW TO PLAY", ScreenWidth/2, float64(cardY+28), 2.2, ColorTextDark)

	rules := []string{
		"1. EXACTLY 1 CAPY PER ROW",
		"2. EXACTLY 1 CAPY PER COLUMN",
		"3. EXACTLY 1 CAPY PER COLOR ZONE",
		"4. NO TOUCHING (EVEN DIAGONALLY)",
	}
	for i, line := range rules {
		drawTextLeft(dst, line, float64(cardX+20), float64(cardY+64+float32(i*24)), 1.45, ColorTextDark)
	}

	miniSize := float32(42)
	gridStartX := float32(ScreenWidth/2) - (miniSize*3)/2
	gridStartY := cardY + 178

	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			cx := gridStartX + float32(c)*miniSize
			cy := gridStartY + float32(r)*miniSize
			bg := RegionColors[1]
			if r == 1 && c == 1 {
				bg = RegionColors[0]
			}
			vector.DrawFilledRect(dst, cx, cy, miniSize, miniSize, bg, false)
			vector.StrokeRect(dst, cx, cy, miniSize, miniSize, 2, ColorBorder, false)

			if r == 1 && c == 1 {
				drawCenteredSprite(dst, sprites.CapyIdle1, cx, cy, miniSize, 0.85)
			} else {
				drawCenteredSprite(dst, sprites.Cross, cx, cy, miniSize, 0.55)
			}
		}
	}

	drawTextCentered(dst, "CLICK: X -> CAPY -> CLEAR", ScreenWidth/2, float64(cardY+332), 1.4, ColorTextMuted)
	drawTextCentered(dst, "DRAG: PAINT X  |  Z: UNDO", ScreenWidth/2, float64(cardY+354), 1.4, ColorTextMuted)

	closeBtn.Draw(dst, px, py, pressed)
}