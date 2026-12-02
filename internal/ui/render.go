package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/rmerezha/capyqueens/internal/board"
)

// BoardLayout stores the computed screen-space pixel bounds and cell size for an N×N board.
type BoardLayout struct {
	OriginX  int
	OriginY  int
	CellSize int
	TotalW   int
	TotalH   int
}

// ComputeBoardLayout calculates centered pixel dimensions for a grid of size gridSize×gridSize.
func ComputeBoardLayout(gridSize int) BoardLayout {
	if gridSize <= 0 {
		gridSize = 5
	}
	cellSize := BoardAreaSize / gridSize
	total := cellSize * gridSize
	ox := (ScreenWidth - total) / 2
	oy := BoardOriginY + (BoardAreaSize-total)/2
	return BoardLayout{
		OriginX:  ox,
		OriginY:  oy,
		CellSize: cellSize,
		TotalW:   total,
		TotalH:   total,
	}
}

// CellAt converts canvas pixel coordinates (px, py) into zero-based (row, col) indices.
// It returns ok=false when the pointer lies outside the active board bounds.
func (l BoardLayout) CellAt(px, py int, gridSize int) (int, int, bool) {
	if px < l.OriginX || py < l.OriginY || px >= l.OriginX+l.TotalW || py >= l.OriginY+l.TotalH {
		return -1, -1, false
	}
	col := (px - l.OriginX) / l.CellSize
	row := (py - l.OriginY) / l.CellSize
	if row < 0 || row >= gridSize || col < 0 || col >= gridSize {
		return -1, -1, false
	}
	return row, col, true
}

// DrawBoard renders the sanctuary tiles, conflict highlights, cell markers/capybaras,
// and auto-tiled thick borders between distinct color regions.
func DrawBoard(dst *ebiten.Image, b *board.Board, val board.ValidationResult, sprites *SpriteSet, tick int) {
	if b == nil {
		return
	}

	layout := ComputeBoardLayout(b.Size)
	cs := float32(layout.CellSize)

	conflictMap := make(map[board.Coord]bool, len(val.Conflicts))
	for _, c := range val.Conflicts {
		conflictMap[c] = true
	}

	vector.DrawFilledRect(
		dst,
		float32(layout.OriginX-4),
		float32(layout.OriginY-4),
		float32(layout.TotalW+8),
		float32(layout.TotalH+8),
		ColorBorder,
		false,
	)

	for r := 0; r < b.Size; r++ {
		for c := 0; c < b.Size; c++ {
			x := float32(layout.OriginX + c*layout.CellSize)
			y := float32(layout.OriginY + r*layout.CellSize)

			regColor := RegionColor(b.Region(r, c))
			vector.DrawFilledRect(dst, x, y, cs, cs, regColor, false)

			accent := color.RGBA{
				R: clampSub(regColor.R, 14),
				G: clampSub(regColor.G, 14),
				B: clampSub(regColor.B, 14),
				A: 0xFF,
			}
			if (r+c)%2 == 0 {
				vector.DrawFilledRect(dst, x+4, y+4, 3, 3, accent, false)
				vector.DrawFilledRect(dst, x+cs-8, y+cs-7, 2, 2, accent, false)
			} else {
				vector.DrawFilledRect(dst, x+cs-8, y+5, 3, 3, accent, false)
			}

			if conflictMap[board.Coord{Row: r, Col: c}] {
				vector.DrawFilledRect(dst, x, y, cs, cs, ColorConflictBg, false)
			}

			vector.StrokeRect(dst, x, y, cs, cs, 1, ColorGridThin, false)

			switch b.State(r, c) {
			case board.StateCross:
				drawCenteredSprite(dst, sprites.Cross, x, y, cs, 0.52)
			case board.StateQueen:
				var spr *ebiten.Image
				if val.Solved {
					spr = sprites.CapyVictory
				} else if conflictMap[board.Coord{Row: r, Col: c}] {
					spr = sprites.CapyConflict
				} else if (tick/30)%2 == 0 {
					spr = sprites.CapyIdle1
				} else {
					spr = sprites.CapyIdle2
				}
				drawCenteredSprite(dst, spr, x, y, cs, 0.84)
			}
		}
	}

	borderW := float32(3)
	for r := 0; r < b.Size; r++ {
		for c := 0; c < b.Size; c++ {
			x := float32(layout.OriginX + c*layout.CellSize)
			y := float32(layout.OriginY + r*layout.CellSize)
			reg := b.Region(r, c)

			if r == 0 || b.Region(r-1, c) != reg {
				vector.DrawFilledRect(dst, x, y, cs, borderW, ColorBorder, false)
			}
			if r == b.Size-1 || b.Region(r+1, c) != reg {
				vector.DrawFilledRect(dst, x, y+cs-borderW, cs, borderW, ColorBorder, false)
			}
			if c == 0 || b.Region(r, c-1) != reg {
				vector.DrawFilledRect(dst, x, y, borderW, cs, ColorBorder, false)
			}
			if c == b.Size-1 || b.Region(r, c+1) != reg {
				vector.DrawFilledRect(dst, x+cs-borderW, y, borderW, cs, ColorBorder, false)
			}
		}
	}
}

func drawCenteredSprite(dst, spr *ebiten.Image, cellX, cellY, cellSize float32, ratio float64) {
	if spr == nil {
		return
	}
	sw := float64(spr.Bounds().Dx())
	sh := float64(spr.Bounds().Dy())
	target := float64(cellSize) * ratio
	scale := target / sw

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(scale, scale)
	tx := float64(cellX) + (float64(cellSize)-sw*scale)/2
	ty := float64(cellY) + (float64(cellSize)-sh*scale)/2
	op.GeoM.Translate(tx, ty)
	dst.DrawImage(spr, op)
}

func clampSub(v, delta uint8) uint8 {
	if v < delta {
		return 0
	}
	return v - delta
}