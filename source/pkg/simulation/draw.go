package simulation

import (
	"log"
	"simulation-soiree/source/pkg/drawing"

	"github.com/hajimehoshi/ebiten/v2"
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

	tileUIJSON, err := drawing.NewTilemapJSON("assets/UI/uiMap.json")
	if err != nil {
		log.Fatal(err)
	}

	if s.SelectedAgent != "" {
		_, ag := s.Board.AgentManager.GetAgent(s.SelectedAgent)
		drawing.DrawBoard(screen, tilemapJSON)
		drawing.DrawUI(screen, tileUIJSON, ag)
		drawing.DrawAgents(screen, s.Board.AgentManager.Agents, ag, s.Debug)
	} else {
		drawing.DrawBoard(screen, tilemapJSON)
		drawing.DrawUI(screen, tileUIJSON, nil)
		drawing.DrawAgents(screen, s.Board.AgentManager.Agents, nil, s.Debug)
	}

	if !ebiten.IsKeyPressed(ebiten.KeySpace) {
		s.UI.Draw(screen)
	}

}
