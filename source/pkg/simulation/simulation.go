package simulation

import (
	"fmt"
	"github.com/ebitenui/ebitenui"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/color"
	"math/rand"
	"simulation-soiree/source/pkg/agent"
	"simulation-soiree/source/pkg/environment"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
	"time"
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
	Environment     *agent.Environment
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

	// TODO: Add UI
	UI *ebitenui.UI
}

func NewSimulation() Simulation {
	sim := Simulation{}

	// Initialize environment
	sim.Environment = agent.NewEnvironment(50, 50) // Match the board dimensions

	// Setup zones and stands
	setupEnvironment(sim.Environment)

	// Create initial participants
	for i := 0; i < 14; i++ {
		participant := createParticipant(fmt.Sprintf("%d", i), sim.Environment) // TODO change name
		sim.Environment.AddParticipant(participant)
	}

	// Create security agents for each zone
	for i, zone := range sim.Environment.Zones {
		securityAgent := &agent.SecurityAgent{
			Agent: agent.Agent{
				ID:          fmt.Sprintf("%d", i), // TODO change name
				VisionRange: 100,
				Position:    position.Position{X: zone.Position.X, Y: zone.Position.Y},
				Environment: sim.Environment,
			},
			AssignedZone:      zone,
			PatrolInterval:    30 * time.Second,
			CurrentPointIndex: 0,
		}
		securityAgent.InitializePatrolPoints()
		sim.Environment.AddSecurityAgent(securityAgent)
	}

	sim.ScreenWidth = ScreenWidth
	sim.ScreenHeight = ScreenHeight
	sim.TPS = 20

	return sim
}

func setupEnvironment(env *agent.Environment) {
	// Create consumables
	drinks := map[string]*object.Consumable{
		"beer": {
			Name:              "Beer",
			Price:             5.0,
			DrunkennessEffect: 15.0,
			SatietyEffect:     2.0,
		},
		"cocktail": {
			Name:              "Cocktail",
			Price:             8.0,
			DrunkennessEffect: 20.0,
			SatietyEffect:     1.0,
		},
		"water": {
			Name:              "Water",
			Price:             1.0,
			DrunkennessEffect: -5.0,
			SatietyEffect:     0.0,
		},
	}

	// Create zones
	barZone := env.AddZone(
		environment.BAR,
		position.Position{X: 20, Y: 20},
		50,
	)

	// Add toilet zone
	env.AddZone(
		environment.TOILETTES,
		position.Position{X: 35, Y: 35},
		20,
	)

	// Create stands
	mainBar := &object.Stand{
		Type:            object.BAR,
		ServiceCapacity: 3,
		Position:        position.Position{X: 20, Y: 20},
		Consumables:     []*object.Consumable{drinks["beer"], drinks["cocktail"], drinks["water"]},
	}

	env.AddStand(mainBar, barZone)
}

func createParticipant(id string, env *agent.Environment) *agent.Participant {
	// Random personality distribution
	personalities := []agent.PersonalityType{
		agent.PARTY_LOVER,
		agent.SOCIAL,
		agent.FOODIE,
		agent.ECONOMICAL,
	}

	personality := personalities[rand.Intn(len(personalities))]

	return &agent.Participant{
		Agent: agent.Agent{
			ID:          id,
			VisionRange: 50,
			Position:    position.Position{X: 20, Y: 12},
			Environment: env,
		},
		Profile: agent.ParticipantProfile{
			Personality:   personality,
			InitialBudget: 50.0,
		},
		State: agent.ParticipantState{
			DrunkennessLevel:   rand.Float64() * 20,
			RemainingBudget:    50.0,
			CurrentActivity:    "entering",
			LastActivityChange: time.Now(),
		},
	}
}
