package types

import (
	"fmt"
	"math"
	"math/rand"
)

type HumanStats struct {
	Sociability int
	Acuity      int
}

type HumanBody struct {
	Hungriness  float64
	Thirstiness float64
	DanceDesire float64
	PeeNeed     float64
	Drunkenness float64
}

type Action int

type StackAction []Action

const (
	NOOP Action = iota
	MOVE
	EAT
	DRINK
	DANCE
	PEE
)

func (h *Agent) MoveToCell(cell *Cell) {
	h.Position = cell
	h.Body.Hungriness += 0.2
	h.Body.Thirstiness += 0.1
	h.Body.DanceDesire += 0.1
}

func (h *Agent) actionToStr() (action string) {
	switch h.Action {
	case NOOP:
		action = "NOOP"
	case MOVE:
		action = "MOVE"
	case EAT:
		action = "EAT"
	case DRINK:
		action = "DRINK"
	case DANCE:
		action = "DANCE"
	case PEE:
		action = "PEE"
	}
	return
}

type Agent struct {
	ID        string
	Type      rune
	Profile   rune
	Body      HumanBody
	Stats     HumanStats
	SpriteNum int

	Board *Board

	Position        *Cell
	Target          *Cell
	MovingToTarget  bool
	MovingDirection int
	FrameCount      int
	CurrentPath     []*Point2D
	MapVision       [][]Cell

	ComOut agentToManager
	ComIn  managerToAgent

	Action          Action
	StackAction     StackAction
	Looking4Someone bool

	Neighbours    []*Agent
	AgentRelation map[string]string
	AgentCommIn   chan AgentComm
	FriendGroup   *FriendGroup
	Terminated    bool

	String string

	Behavior HumanActions
}

type AgentComm struct {
	Agent   *Agent
	Action  string
	commOut chan AgentComm
}

type FriendGroup struct {
	ID      string
	Base    int
	Members []*Agent
}

const (
	DistanceMultiplier = 0.1
)

func NewHuman(id string, Type rune, body HumanBody, stats HumanStats, mapVision [][]Cell, position *Cell, target *Cell, movingToTarget bool, currentPath []*Point2D, board *Board, comOut agentToManager, comIn managerToAgent, agentRelation map[string]string) *Agent {
	return &Agent{ID: id, Type: Type, Body: body, Stats: stats, MapVision: mapVision, Position: position, Target: target, MovingToTarget: movingToTarget, CurrentPath: currentPath, Board: board, ComOut: comOut, ComIn: comIn, AgentRelation: agentRelation}
}

func (h *Agent) EvaluateOneCell(cell *Cell) float64 {
	var score = 1.0
	threshold := 50.0

	dist := distance(*h.Position, *cell)
	score -= dist * DistanceMultiplier

	if cell.Type == WALL {
		return math.Inf(-1)
	}
	if cell == nil {
		return score
	}

	switch cell.Type {
	case FOOD:
		if h.Body.Hungriness > threshold {
			score += 5
		}
	case BAR:
		if h.Body.Thirstiness > threshold {
			score += 6
		}
		if h.Type == 'H' {
			score += 4
		}
	case TOILETTE:
		if h.Body.PeeNeed > threshold {
			score += 8
		}
	case MUSIC:
		if h.Body.Hungriness < threshold && h.Body.Thirstiness < threshold && h.Body.PeeNeed < threshold {
			score += 10
		} else {
			score += 3
		}
	}

	return score
}

func (h *Agent) BestMove(surroundingCell []*Cell) *Cell {
	best := 0.
	indexBest := -1
	for i, v := range surroundingCell {
		score := h.EvaluateOneCell(v)
		if score > best {
			indexBest = i
			best = score
		}
	}

	if indexBest != -1 && surroundingCell[indexBest].Position.X != h.Position.Position.X && surroundingCell[indexBest].Position.Y != h.Position.Position.Y {
		return surroundingCell[indexBest]
	}

	valid := false
	randCell := &Cell{}
	for !valid {
		n := len(surroundingCell)
		randCell = surroundingCell[rand.Intn(n)]
		if h.Board.IsValidCell(randCell) && randCell.Type != WALL {
			valid = true
		}
	}

	return randCell
}

func (h *Agent) GetNeighboursWithinAcuity() []*Cell {
	neighbours := h.Board.GetNeighbours(*h.Position)
	visited := make(map[*Cell]bool)
	for i := 1; i < h.Stats.Acuity; i++ {
		for _, neighbour := range neighbours {
			if neighbour == nil {
				continue
			}
			if _, ok := visited[neighbour]; !ok {
				visited[neighbour] = true
				neighbours = append(neighbours, h.Board.GetNeighbours(*neighbour)...)
			}
		}
	}

	return neighbours
}

func (h *Agent) Perceive() {
	cases := make([]*Cell, 0)
	cases = append(cases, h.Position)
	cases = append(cases, h.Board.GetNeighbours(*h.Position)...)
	for _, v := range h.GetNeighboursWithinAcuity() {
		if v == nil {
			continue
		}
		h.MapVision[v.Position.X][v.Position.Y] = *v
	}
}

func (h *Agent) AsLeft() bool {
	return h.Body.Hungriness >= 100 || h.Body.Thirstiness >= 100 || h.Body.PeeNeed >= 100 || h.Body.Drunkenness >= 100
}

func (h *Agent) AsNoFriend() bool {
	return len(h.FriendGroup.Members) <= 1 && h.FriendGroup.Base != 1
}

func (h *Agent) CloseUpdate() {
	if h.AsNoFriend() {
		h.ComOut = agentToManager{AgentID: h.ID, Action: "leaveNoFriends", Pos: h.Position, commOut: make(chan managerToAgent)}
		h.Board.AgentManager.messIn <- h.ComOut
	}
	if h.AsLeft() {
		h.ComOut = agentToManager{AgentID: h.ID, Action: "leave", Pos: h.Position, commOut: make(chan managerToAgent)}
		h.Board.AgentManager.messIn <- h.ComOut
	}
	if h.Body.Drunkenness < 0 {
		h.Body.Drunkenness = 0
	}
	if h.Body.Hungriness < 0 {
		h.Body.Hungriness = 0
	}
	if h.Body.Thirstiness < 0 {
		h.Body.Thirstiness = 0
	}

}

func (h *Agent) UpdateAgent() {
	h.Terminated = false
	h.Perceive()
	h.Behavior.Deliberate()
	h.Behavior.Act()
	h.CloseUpdate()
	h.String = h.ToString()
}

func (h *Agent) ToString() string {
	drinkType := ""
	if h.Type == 'H' {
		drinkType = "Hard Drinker"
	} else {
		drinkType = "Soft Drinker"
	}
	profile := ""
	if h.Type == 'S' {
		profile = "sociable"
	} else {
		profile = "Unsociable"
	}
	str := h.ID + " " + h.Position.ToString() + "\n"
	str += drinkType + "\n"
	str += profile + " " + h.FriendGroup.ID + "\n\n"
	str += "--- Body ---" + "\n"
	str += "Hungriness : " + fmt.Sprintf("%d", int(h.Body.Hungriness)) + "\n"
	str += "Thirstiness : " + fmt.Sprintf("%d", int(h.Body.Thirstiness)) + "\n"
	//str += "DanceDesire : " + fmt.Sprintf("%d", int(h.Body.DanceDesire)) + "\n"
	str += "PeeNeed : " + fmt.Sprintf("%d", int(h.Body.PeeNeed)) + "\n"
	str += "Drunkenness : " + fmt.Sprintf("%d", int(h.Body.Drunkenness)) + "\n\n"

	str += "Doing : " + h.actionToStr()
	return str
}
