package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"simulation-soiree/source/pkg/drawing"
)

func (s *Simulation) Draw(screen *ebiten.Image) {
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		s.cameraX += 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		s.cameraX -= 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		s.cameraY += 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		s.cameraY -= 10
	}

	tilemapJSON, err := drawing.NewTilemapJSON("assets/map/mapParking.json")
	if err != nil {
		log.Fatal(err)
	}

	drawing.DrawBoard(screen, tilemapJSON)
	drawing.DrawAgents(screen, s.Board.AgentManager.Agents)
}
