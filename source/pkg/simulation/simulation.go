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

func getFriendGroup(p rune, friendNbr int, id int, agentListCopied []*types.Agent) *types.FriendGroup {

	var friendGroup []*types.Agent
	for i := 0; i < friendNbr; i++ {
		if len(agentListCopied)-1 > i {
			friendGroup = append(friendGroup, agentListCopied[i])
			agentListCopied[i].Profile = p
		}
	}

	return &types.FriendGroup{ID: fmt.Sprintf("friendGroup-%d", id), Members: friendGroup, Base: friendNbr}
}

func setFriendsGroup(sim *Simulation) {

	agentListCopied := make([]*types.Agent, len(sim.Board.AgentManager.Agents))
	_ = copy(agentListCopied, sim.Board.AgentManager.Agents)

	rand.Shuffle(len(agentListCopied), func(i, j int) {
		agentListCopied[i], agentListCopied[j] = agentListCopied[j], agentListCopied[i]
	})
	id := 0

	for len(agentListCopied) > 0 {
		var friendGrp *types.FriendGroup

		if len(agentListCopied) == 1 {
			friendGrp = &types.FriendGroup{ID: fmt.Sprintf("friendGroup-%d", id), Members: []*types.Agent{agentListCopied[0]}, Base: 1}
			agentListCopied[0].Profile = 'U'
		} else {
			if rand.Intn(3) == 0 {
				profile := 'S'
				friendNbr := rand.Intn(3) + 2
				if len(agentListCopied)-1 < friendNbr {
					friendNbr = len(agentListCopied) - 1
				}
				friendGrp = getFriendGroup(profile, friendNbr, id, agentListCopied)
			} else {
				profile := 'U'
				friendNbr := rand.Intn(2)
				if len(agentListCopied)-1 < friendNbr {
					friendNbr = len(agentListCopied) - 1
				}
				if friendNbr != 0 {
					friendGrp = getFriendGroup(profile, friendNbr, id, agentListCopied)
				} else {
					friendGrp = &types.FriendGroup{ID: fmt.Sprintf("friendGroup-%d", id), Members: []*types.Agent{agentListCopied[0]}, Base: 1}
				}
			}
		}

		for _, friend := range friendGrp.Members {
			friend.FriendGroup = friendGrp
		}

		for _, agtFriend := range friendGrp.Members {
			for i, agt := range agentListCopied {
				if agt.ID == agtFriend.ID {
					agentListCopied = append(agentListCopied[:i], agentListCopied[i+1:]...)
				}
			}
		}
		id++
	}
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
			Type: []rune{'S', 'H'}[rand.Intn(2)], //Soft or Hard Drinkers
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

	setFriendsGroup(&sim)

	sim.ScreenWidth = ScreenWidth
	sim.ScreenHeight = ScreenHeight

	sim.TPS = 20

	return sim
}
