package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"simulation-soiree/source/pkg/drawing"
)

func (s *Simulation) Draw(screen *ebiten.Image) {

	if ebiten.IsKeyPressed(ebiten.KeyD) {
		s.Board.AgentManager.Agents[0].Position.Position.X += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		s.Board.AgentManager.Agents[0].Position.Position.X -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		s.Board.AgentManager.Agents[0].Position.Position.Y += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		s.Board.AgentManager.Agents[0].Position.Position.Y -= 1
	}

	tilemapJSON, err := drawing.NewTilemapJSON("assets/map/mapParking.json")
	if err != nil {
		log.Fatal(err)
	}

	drawing.DrawBoard(screen, tilemapJSON)
	drawing.DrawAgents(screen, s.Board.AgentManager.Agents, s.Board)

	if !ebiten.IsKeyPressed(ebiten.KeySpace) {
		s.UI.Draw(screen)
	}
}
