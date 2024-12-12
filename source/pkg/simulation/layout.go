package simulation

import "github.com/hajimehoshi/ebiten/v2"

func (s *Simulation) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return ebiten.WindowSize()
}
