package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// SpriteSet holds all procedurally generated pixel-art textures used across the UI.
type SpriteSet struct {
	CapyIdle1    *ebiten.Image
	CapyIdle2    *ebiten.Image
	CapyConflict *ebiten.Image
	CapyVictory  *ebiten.Image
	Cross        *ebiten.Image
	Crown        *ebiten.Image
	Yuzu         *ebiten.Image
}

// NewSpriteSet rasterizes all embedded ASCII pixel-art matrices into Ebitengine images.
func NewSpriteSet() *SpriteSet {
	palette := map[rune]color.RGBA{
		'.': {A: 0x00},
		'O': {R: 0x3B, G: 0x28, B: 0x1C, A: 0xFF},
		'B': {R: 0x9E, G: 0x68, B: 0x43, A: 0xFF},
		'L': {R: 0xBD, G: 0x84, B: 0x5B, A: 0xFF},
		'D': {R: 0x6E, G: 0x45, B: 0x2B, A: 0xFF},
		'G': {R: 0xF5, G: 0xC8, B: 0x42, A: 0xFF},
		'Y': {R: 0xFF, G: 0xEB, B: 0x85, A: 0xFF},
		'E': {R: 0x24, G: 0x18, B: 0x11, A: 0xFF},
		'N': {R: 0x4A, G: 0x30, B: 0x20, A: 0xFF},
		'U': {R: 0xF5, G: 0x9D, B: 0x2A, A: 0xFF},
		'K': {R: 0x4E, G: 0x8C, B: 0x47, A: 0xFF},
		'R': {R: 0xE0, G: 0x3C, B: 0x3C, A: 0xFF},
		'W': {R: 0x69, G: 0xC5, B: 0xE8, A: 0xFF},
		'S': {R: 0xFF, G: 0xF7, B: 0xB2, A: 0xFF},
	}

	capyIdle1Art := []string{
		"........................",
		".......O...O...O........",
		".......OG.OGO.GO........",
		".......OGGGGGYGO........",
		".......OOOOOOOOO........",
		"......OBBBBBBBBBO.......",
		".....OBLLLLLLLLLBO......",
		"....OOBLLLLLLLLLLBO.....",
		"....OBOBLLLELLLLLLBO....",
		"...OBBBLLLLLLLLLLLLBO...",
		"...OBNNLLLLLLLLLLLLBO...",
		"...OBBBLLLLLLLLLLLLBO...",
		"....OOBBBBBBBBBBBBBO....",
		".....OBBBBBBBBBBBBBO....",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		".....OBBBBBBBBBBBBBO....",
		".....ODDO......ODDO.....",
		".....ODDO......ODDO.....",
		"......OO........OO......",
		"........................",
		"........................",
	}

	capyIdle2Art := []string{
		"........................",
		"........................",
		".......O...O...O........",
		".......OG.OGO.GO........",
		".......OGGGGGYGO........",
		".......OOOOOOOOO........",
		"......OBBBBBBBBBO.......",
		".....OBLLLLLLLLLBO......",
		"....OOBLLLLLLLLLLBO.....",
		"....OBOBLLLELLLLLLBO....",
		"...OBBBLLLLLLLLLLLLBO...",
		"...OBNNLLLLLLLLLLLLBO...",
		"...OBBBLLLLLLLLLLLLBO...",
		"....OOBBBBBBBBBBBBBO....",
		".....OBBBBBBBBBBBBBO....",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		".....OBBBBBBBBBBBBBO....",
		".....ODDO......ODDO.....",
		"......OO........OO......",
		"........................",
		"........................",
	}

	capyConflictArt := []string{
		"........................",
		".......R...R...R........",
		".......RG.RGR.GR........",
		".......RGGGGGYGR........",
		".......RRRRRRRRR........",
		"......RBBBBBBBBBR.......",
		".....RBLLLLLLLLLBR......",
		"....RRBLLLLLLLLLLBR.....",
		"....RBRBLLLELLLLLLBR....",
		"...RBBBLLLLLLLLLLLLBR...",
		"...RBNNLLLLLLLLLLLLBR...",
		"...RBBBLLLLLLLLLLLLBR...",
		"....RRBBBBBBBBBBBBBR....",
		".....RBBBBBBBBBBBBBR....",
		"....RBBBBBBBBBBBBBBR....",
		"....RBBBBBBBBBBBBBBR....",
		"....RBBBBBBBBBBBBBBR....",
		"....RBBBBBBBBBBBBBBR....",
		".....RBBBBBBBBBBBBBR....",
		".....RDDR......RDDR.....",
		".....RDDR......RDDR.....",
		"......RR........RR......",
		"........................",
		"........................",
	}

	capyVictoryArt := []string{
		"....S.............S.....",
		"...SSS.O...O...O.SSS....",
		"....S..OG.OGO.GO..S.....",
		".......OGGGGGYGO........",
		".......OOOOOOOOO........",
		"......OBBBBBBBBBO.......",
		".....OBLLLLLLLLLBO......",
		"....OOBLLLLLLLLLLBO.....",
		"....OBOBLLLELLLLLLBO....",
		"...OBBBLLLELELLLLLLBO...",
		"...OBNNLLLLLLLLLLLLBO...",
		"...OBBBLLLLLLLLLLLLBO...",
		"....OOBBBBBBBBBBBBBO....",
		".....OBBBBBBBBBBBBBO....",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		"....OBBBBBBBBBBBBBBBO...",
		".....OBBBBBBBBBBBBBO....",
		".....ODDO......ODDO.....",
		".....ODDO......ODDO.....",
		"......OO........OO......",
		"........................",
		"........................",
	}

	crossArt := []string{
		"................",
		"................",
		"..OO........OO..",
		"..OOO......OOO..",
		"...OOO....OOO...",
		"....OOO..OOO....",
		".....OOOOOO.....",
		"......OOOO......",
		"......OOOO......",
		".....OOOOOO.....",
		"....OOO..OOO....",
		"...OOO....OOO...",
		"..OOO......OOO..",
		"..OO........OO..",
		"................",
		"................",
	}

	crownArt := []string{
		"................",
		"................",
		"................",
		"..O....OO....O..",
		"..OO..OGGO..OO..",
		"..OGOOGGGGOOGO..",
		"..OGGGGGGGGGGO..",
		"..OGGYGGGGYGGO..",
		"..OGGGGGGGGGGO..",
		"..OOOOOOOOOOOO..",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	}

	yuzuArt := []string{
		"................",
		".......KK.......",
		"......KKKK......",
		".....OOOOOO.....",
		"....OUUUUUUO....",
		"...OUUYYYUUUO...",
		"...OUUYUUUUUO...",
		"...OUUUUUUUUO...",
		"....OUUUUUUO....",
		".....OOOOOO.....",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	}

	return &SpriteSet{
		CapyIdle1:    buildSprite(capyIdle1Art, palette),
		CapyIdle2:    buildSprite(capyIdle2Art, palette),
		CapyConflict: buildSprite(capyConflictArt, palette),
		CapyVictory:  buildSprite(capyVictoryArt, palette),
		Cross:        buildSprite(crossArt, palette),
		Crown:        buildSprite(crownArt, palette),
		Yuzu:         buildSprite(yuzuArt, palette),
	}
}

func buildSprite(rows []string, palette map[rune]color.RGBA) *ebiten.Image {
	h := len(rows)
	w := len(rows[0])
	img := ebiten.NewImage(w, h)
	for y, row := range rows {
		for x, ch := range row {
			if c, ok := palette[ch]; ok && c.A > 0 {
				img.Set(x, y, c)
			}
		}
	}
	return img
}