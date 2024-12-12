package simulation

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/color"
	"math/rand"
	"simulation-soiree/source/pkg/types"
)

const (
	ScreenWidth  = 800
	ScreenHeight = 800
)

type Sprite struct {
	Img          *ebiten.Image
	X, Y, Dx, Dy float64
}

type Simulation struct {
	Board *types.Board

	ScreenWidth     int
	ScreenHeight    int
	backgroundColor color.RGBA
	TPS             int

	Player       *Sprite
	Sprites      []*Sprite
	TilemapImage *ebiten.Image
	Colliders    []image.Rectangle

	cameraX, cameraY float64
	zoomFactor       float64
}

func NewSimulation() Simulation {

	sim := Simulation{}

	fmt.Println(sim)

	sim.Board = types.NewBoard()
	sim.Board.Generate()
	sim.Board.AgentManager.Start()

	fmt.Println("BOARD:", sim.Board)

	for i := 0; i < 15; i++ {
		ag := &types.Agent{
			ID:             fmt.Sprintf("ag-%d", i),
			Position:       sim.Board.Cases[25+i][25+i],
			SpriteNum:      rand.Intn(9),
			Target:         nil,
			MovingToTarget: false,
			CurrentPath:    nil,
			Board:          sim.Board,
			AgentRelation:  make(map[string]string),
			AgentCommIn:    make(chan types.AgentComm),
		}

		sim.Board.AgentManager.Agents = append(sim.Board.AgentManager.Agents, ag)
		sim.Board.AgentManager.Count++

	}

	sim.ScreenWidth = ScreenWidth
	sim.ScreenHeight = ScreenHeight

	sim.TPS = 5

	fmt.Println(sim.Board.AgentManager.Agents)

	return sim
}
