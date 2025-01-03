package types

import (
	"fmt"
	"math/rand"
	"time"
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

func (h *Agent) MoveToHexagon(cell *Cell) {
	h.Position = cell
	h.Body.Hungriness += 0.2
	h.Body.Thirstiness += 0.4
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

	Behavior HumanActions

	Profil       ProfilParticipant
	Etat         EtatParticipant
	Satisfaction SatisfactionJauges
}

// Constantes
const (
	MAX_IVRESSE            = 100.0
	MAX_SATISFACTION       = 100.0
	SEUIL_CRITIQUE_IVRESSE = 80.0
	SEUIL_DEPART           = 20.0
	DISTANCE_INTERACTION   = 2.0
	VITESSE_DEPLACEMENT    = 1
	RAYON_RONDE            = 5
)

// Types de personnalité
type PersonnaliteType string

const (
	ECONOME  PersonnaliteType = "ECONOME"
	FETARD   PersonnaliteType = "FETARD"
	GOURMAND PersonnaliteType = "GOURMAND"
	SOCIABLE PersonnaliteType = "SOCIABLE"
)

// Profil statique du participant
type ProfilParticipant struct {
	Personnalite    PersonnaliteType
	SeuilTolerance  float64
	RayonSocial     float64
	TauxMetabolisme float64
	BudgetInitial   float64
}

// État dynamique du participant
type EtatParticipant struct {
	NiveauIvresse       float64
	EnvieBoisson        float64
	EnvieNourriture     float64
	EnvieMusique        float64
	BesoinEspacePerso   float64
	EnvieToilette       float64
	BudgetRestant       float64
	TempsDepuisToilette time.Duration
	EstPartiFlag        bool
}

// Jauges de satisfaction
type SatisfactionJauges struct {
	SatisfactionGlobale    float64
	SatisfactionBoisson    float64
	SatisfactionNourriture float64
	SatisfactionMusique    float64
	SatisfactionEspace     float64
	SatisfactionSociale    float64
	SatisfactionBudget     float64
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

const (
	DistanceMultiplier = 0.5
)

func (h *Agent) EvaluateOneCell(cell *Cell) float64 {
	var score = 1.0

	dist := distance(*h.Position, *cell)
	score -= dist * DistanceMultiplier

	if cell == nil {
		return score
	}

	//switch cell.Type {}

	for _, nb := range h.Board.GetNeighbours(*cell) {
		if nb.Type == NONE {
			break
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

func (h *Agent) Perceive() {
	listHumans := make([]*Agent, 0)
	cases := make([]*Cell, 0)
	cases = append(cases, h.Position)
	cases = append(cases, h.Board.GetNeighbours(*h.Position)...)
	for _, v := range cases {
		for _, p := range v.Agents {
			fmt.Println("cases", v)
			listHumans = append(listHumans, p)
		}
	}
	h.Neighbours = listHumans
	fmt.Println("h.Neighbours", h.Neighbours)
	for _, v := range h.Behavior.GetNeighboursWithinAcuity() {
		fmt.Println("accuity", v)
		if v == nil {
			continue
		}
		h.MapVision[v.Position.X][v.Position.Y] = *v
	}
}

func (h *Agent) UpdateAgent() {
	h.Terminated = false
	h.Perceive()
	//h.Behavior.Deliberate()
	//h.Behavior.Act()
}
