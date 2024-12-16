package types

type HumanStats struct {
	Sociability int
	Acuity      int
}

type HumanBody struct {
	Hungriness  float64
	Thirstiness float64
}

type Action int

type StackAction []Action

const (
	NOOP Action = iota
	MOVE
)

func (h *Agent) actionToStr() (action string) {
	switch h.Action {
	case NOOP:
		action = "NOOP"
	case MOVE:
		action = "MOVE"
	}
	return
}

type Agent struct {
	ID        string
	Type      rune
	Stats     HumanStats
	SpriteNum int

	Board *Board

	Position       *Cell
	Target         *Cell
	MovingToTarget bool
	CurrentPath    []*Point2D

	ComOut agentToManager
	ComIn  managerToAgent

	Action          Action
	StackAction     StackAction
	Looking4Someone bool

	Neighbours    []*Agent
	AgentRelation map[string]string
	AgentCommIn   chan AgentComm
	FriendGroup   *FriendGroup
}

type AgentComm struct {
	Agent   *Agent
	Action  string
	commOut chan AgentComm
}

type FriendGroup struct {
	ID      string
	members []*Agent
}
