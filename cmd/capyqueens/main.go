package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/rmerezha/capyqueens/internal/ui"
)

type Game struct {
	app *ui.App
}

func (g *Game) Update() error {
	return g.app.Update()
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.app.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ui.ScreenWidth, ui.ScreenHeight
}

func main() {
	ebiten.SetWindowSize(ui.ScreenWidth, ui.ScreenHeight)
	ebiten.SetWindowTitle("CapyQueens")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetScreenFilterEnabled(false)

	game := &Game{
		app: ui.NewApp(),
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}