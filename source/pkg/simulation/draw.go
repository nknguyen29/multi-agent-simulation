package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"simulation-soiree/source/pkg/drawing"
)

func (s *Simulation) Draw(screen *ebiten.Image) {

	tilemapJSON, err := drawing.NewTilemapJSON("assets/map/mapParking.json")
	if err != nil {
		log.Fatal(err)
	}

	drawing.DrawBoard(screen, tilemapJSON)
	drawing.DrawAgents(screen, s.Board.AgentManager.Agents)
}
