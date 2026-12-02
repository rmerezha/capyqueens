// Package ui implements the pixel-art rendering, layout geometry, interactive
// widgets, and screen state machine for CapyQueens using Ebitengine.
package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	// ScreenWidth is the virtual logical canvas width in pixels.
	ScreenWidth = 480
	// ScreenHeight is the virtual logical canvas height in pixels.
	ScreenHeight = 640

	// BoardAreaSize is the maximum pixel dimension reserved for the square puzzle grid.
	BoardAreaSize = 416
	// BoardOriginX is the horizontal offset centering the board area on the canvas.
	BoardOriginX = (ScreenWidth - BoardAreaSize) / 2
	// BoardOriginY is the vertical top offset of the puzzle board area.
	BoardOriginY = 112
)

// Warm wood and sanctuary UI color palette.
var (
	ColorBg          = color.RGBA{R: 0xF7, G: 0xEF, B: 0xE2, A: 0xFF}
	ColorWoodDark    = color.RGBA{R: 0x4A, G: 0x35, B: 0x25, A: 0xFF}
	ColorWoodMid     = color.RGBA{R: 0x7A, G: 0x56, B: 0x3A, A: 0xFF}
	ColorWoodLight   = color.RGBA{R: 0xC8, G: 0x9D, B: 0x6C, A: 0xFF}
	ColorWoodHover   = color.RGBA{R: 0xD9, G: 0xAE, B: 0x7E, A: 0xFF}
	ColorWoodPressed = color.RGBA{R: 0xA8, G: 0x7E, B: 0x50, A: 0xFF}
	ColorDisabled    = color.RGBA{R: 0xD6, G: 0xCB, B: 0xBC, A: 0xFF}
	ColorAccent      = color.RGBA{R: 0xE8, G: 0xA8, B: 0x56, A: 0xFF}
	ColorBorder      = color.RGBA{R: 0x3B, G: 0x28, B: 0x1C, A: 0xFF}
	ColorGridThin    = color.RGBA{R: 0x3B, G: 0x28, B: 0x1C, A: 0x48}
	ColorTextDark    = color.RGBA{R: 0x3B, G: 0x28, B: 0x1C, A: 0xFF}
	ColorTextLight   = color.RGBA{R: 0xFF, G: 0xFA, B: 0xF0, A: 0xFF}
	ColorTextMuted   = color.RGBA{R: 0x8C, G: 0x7A, B: 0x6B, A: 0xFF}
	ColorConflictBg  = color.RGBA{R: 0xDC, G: 0x37, B: 0x37, A: 0x55}
	ColorOverlay     = color.RGBA{R: 0x24, G: 0x18, B: 0x11, A: 0xAA}
	ColorCardBg      = color.RGBA{R: 0xFA, G: 0xF4, B: 0xEA, A: 0xFF}
	ColorOnsenWater  = color.RGBA{R: 0x8E, G: 0xC9, B: 0xDE, A: 0xFF}
)

// RegionColors defines the nine distinct pastel fills assigned to sanctuary zones.
var RegionColors = []color.RGBA{
	{R: 0xF5, G: 0xDC, B: 0x82, A: 0xFF},
	{R: 0xB8, G: 0xD8, B: 0xBA, A: 0xFF},
	{R: 0xA8, G: 0xD5, B: 0xE5, A: 0xFF},
	{R: 0xF2, G: 0xB8, B: 0xB5, A: 0xFF},
	{R: 0xCF, G: 0xC2, B: 0xE9, A: 0xFF},
	{R: 0xC5, G: 0xD9, B: 0x9B, A: 0xFF},
	{R: 0xF5, G: 0xC7, B: 0x9E, A: 0xFF},
	{R: 0xF3, G: 0xC1, B: 0xD8, A: 0xFF},
	{R: 0xE8, G: 0xC6, B: 0x84, A: 0xFF},
}

// RegionColor returns the pastel fill color for region id, wrapping safely across RegionColors.
func RegionColor(id int) color.RGBA {
	if id < 0 {
		return ColorCardBg
	}
	return RegionColors[id%len(RegionColors)]
}

var pixelFontFace = text.NewGoXFace(basicfont.Face7x13)