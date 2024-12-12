package types

// check if everyone make childs, add age + childs behaviour,

type HumanStats struct {
	Strength    int
	Sociability int
	Acuity      int
}

type HumanBody struct {
	Age    float64
	Gender rune

	Hungriness  float64
	Thirstiness float64

	Tiredness float64
}

type Action int

type StackAction []Action

const (
	NOOP Action = iota
	MOVE
	GET
	BUILD
	SLEEP
	STOREATHOME
	EATFROMHOME
	CREATECLAN
	CREATEVOTENEWMEMBER
	VOTE
	GETRESULT
	LOOK4SOMEONE
	ASK4PROCREATE
	PROCREATE
	FIGHT
)

func (h *Agent) actionToStr() (action string) {
	switch h.Action {
	case NOOP:
		action = "NOOP"
	case MOVE:
		action = "MOVE"
	case GET:
		action = "GET"
	case BUILD:
		action = "BUILD"
	case SLEEP:
		action = "SLEEP"
	case STOREATHOME:
		action = "STOREATHOME"
	case EATFROMHOME:
		action = "EATFROMHOME"
	case CREATECLAN:
		action = "CREATECLAN"
	case CREATEVOTENEWMEMBER:
		action = "CREATEVOTENEWMEMBER"
	case VOTE:
		action = "VOTE"
	case GETRESULT:
		action = "GETRESULT"
	case LOOK4SOMEONE:
		action = "LOOK4SOMEONE"
	case PROCREATE:
		action = "PROCREATE"
	case ASK4PROCREATE:
		action = "ASK4PROCREATE"
	case FIGHT:
		action = "FIGHT"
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
