package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/KeatonSu/super-mario-go/internal/game"
)

func main() {
	ebiten.SetWindowSize(game.ScreenWidth*3, game.ScreenHeight*3)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Super Mario Bros. (Go + Ebitengine Enhanced)")
	ebiten.SetTPS(game.TPS)

	g, err := game.New()
	if err != nil {
		log.Fatalf("failed to initialize game: %v", err)
	}

	if err := ebiten.RunGame(g); err != nil {
		log.Fatalf("game loop exited with error: %v", err)
	}
}
