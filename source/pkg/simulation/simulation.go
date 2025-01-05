package simulation

import (
	"fmt"
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/color"
	"math/rand"
	"simulation-soiree/settings"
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
	Paused          bool
	Debug           bool

	Sprites      []*Sprite
	TilemapImage *ebiten.Image
	Colliders    []image.Rectangle

	cameraX, cameraY float64
	zoomFactor       float64

	SelectedAgent string
	SavedLen      int
	Selector      *widget.List
	AgentDesc     *widget.TextArea

	UI *ebitenui.UI
}

func NewSimulation() Simulation {

	sim := Simulation{}

	sim.Board = types.NewBoard()
	sim.Board.Generate()
	sim.Board.AgentManager.Start()

	for i := 0; i < settings.Setting.Agents.InitialNumber; i++ {
		mapVision := make([][]types.Cell, 50)
		for i := range mapVision {
			mapVision[i] = make([]types.Cell, 50)
			for j := range mapVision[i] {
				mapVision[i][j] = types.Cell{Position: &types.Point2D{X: -1, Y: -1}}
			}
		}
		randPos := []int{-3, -2, -1, 0, 1, 2, 3}
		ag := &types.Agent{
			ID:   fmt.Sprintf("student-%d", i),
			Type: []rune{'S', 'H'}[rand.Intn(2)],
			Body: types.HumanBody{
				Thirstiness: float64(int(rand.NormFloat64()*10 + 10)),
				Hungriness:  float64(int(rand.NormFloat64()*10 + 10)),
			},
			Stats: types.HumanStats{
				Sociability: int(rand.NormFloat64()*10 + 40),
				Acuity:      rand.Intn(2) + 25,
			},
			Position:       sim.Board.Cases[15+randPos[rand.Intn(6)]][11+randPos[rand.Intn(6)]],
			MapVision:      mapVision,
			SpriteNum:      rand.Intn(9),
			Target:         nil,
			MovingToTarget: false,
			CurrentPath:    nil,
			Board:          sim.Board,
			AgentRelation:  make(map[string]string),
			AgentCommIn:    make(chan types.AgentComm),
		}

		sim.Board.AgentManager.Agents = append(sim.Board.AgentManager.Agents, ag)
		ag.Behavior = &types.StudentBehavior{ST: ag}
		sim.Board.AgentManager.Count++

	}

	sim.ScreenWidth = ScreenWidth
	sim.ScreenHeight = ScreenHeight

	sim.TPS = 20

	return sim
}
