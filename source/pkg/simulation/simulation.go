package simulation

import (
	"fmt"
	"image"
	"image/color"

	"math/rand"

	"simulation-soiree/source/pkg/types"

	"github.com/ebitenui/ebitenui"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ScreenWidth    = 800
	ScreenHeight   = 800
	numberOfAgents = 100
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
	Paused          bool
	Debug           bool

	Sprites      []*Sprite
	TilemapImage *ebiten.Image
	Colliders    []image.Rectangle

	cameraX, cameraY float64
	zoomFactor       float64

	SelectedAgent string

	UI *ebitenui.UI
}

func NewSimulation() Simulation {
	sim := Simulation{}

	sim.Board = types.NewBoard()
	sim.Board.Generate()
	sim.Board.AgentManager.Start()

	for i := 0; i < numberOfAgents; i++ {
		envieToilette := 0.0
		if i%2 == 1 {
			envieToilette = 100.0
		}

		ag := &types.Agent{
			ID:             fmt.Sprintf("student-%d", i),
			Position:       sim.Board.Cases[20][12],
			SpriteNum:      rand.Intn(9),
			Target:         nil,
			MovingToTarget: false,
			CurrentPath:    nil,
			Board:          sim.Board,
			AgentRelation:  make(map[string]string),
			AgentCommIn:    make(chan types.AgentComm),
			Etat: types.EtatParticipant{
				EnvieToilette: envieToilette,
			},
		}

		sim.Board.AgentManager.Agents = append(sim.Board.AgentManager.Agents, ag)
		sim.Board.AgentManager.Count++
	}

	sim.ScreenWidth = ScreenWidth
	sim.ScreenHeight = ScreenHeight

	sim.TPS = 20

	return sim
}
