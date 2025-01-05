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
	ScreenWidth  = 1136 // Match the window size from main.go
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

	UI *ebitenui.UI
}

func NewSimulationWithEnvironment(env *agent.Environment) Simulation {
	sim := Simulation{
		Environment:  env,
		ScreenWidth:  ScreenWidth,
		ScreenHeight: ScreenHeight,
		TPS:          20,
		Debug:        false,
		Paused:       false,
	}

	// Initialize UI
	sim.UI = BuildUI(&sim)

	return sim
}

// Below is the NewSimulation function that initializes a default simulation environment with participants and security agents.
// Only used for testing purposes.

func NewSimulation() Simulation {
	sim := Simulation{
		ScreenWidth:  ScreenWidth,
		ScreenHeight: ScreenHeight,
		TPS:          20,
		Debug:        false,
		Paused:       false,
	}

	// Initialize environment with correct dimensions
	sim.Environment = agent.NewEnvironment(50, 50)

	// Setup environment components
	setupEnvironment(sim.Environment)

	// Initialize UI
	sim.UI = BuildUI(&sim)

	// Create participants and security agents
	initializeAgents(&sim)

	return sim
}

func initializeAgents(sim *Simulation) {
	// Create participants
	for i := 0; i < 5; i++ {
		participant := createParticipant(fmt.Sprintf("%d", i), sim.Environment)
		sim.Environment.AddParticipant(participant)
	}

	// Create security agents for each zone
	for i, zone := range sim.Environment.Zones {
		securityAgent := &agent.SecurityAgent{
			Agent: agent.Agent{
				ID:          fmt.Sprintf("%d", i),
				SpriteNum:   rand.Intn(9),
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
}

func setupEnvironment(env *agent.Environment) {
	// Set entrance point
	env.EntrancePoint = position.Position{X: 20, Y: 20}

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

	// Create zones with explicit positions matching the tilemap
	barZone := env.AddZone(
		environment.BAR,
		position.Position{X: 20, Y: 20},
		50,
	)

	env.AddZone(
		environment.ESPACE_DANSE,
		position.Position{X: 35, Y: 35},
		20,
	)

	env.AddZone(
		environment.SCENE,
		position.Position{X: 5, Y: 5},
		20,
	)

	env.AddZone(
		environment.TOILETTES,
		position.Position{X: 35, Y: 15},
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

	startPos := env.EntrancePoint // Start at entrance point

	participant := &agent.Participant{
		Agent: agent.Agent{
			ID:          id,
			SpriteNum:   rand.Intn(9),
			VisionRange: 50,
			Position:    startPos,
			Environment: env,
		},
		Profile: agent.ParticipantProfile{
			Personality:    personality,
			InitialBudget:  50.0,
			MetabolismRate: 1.0,
			SocialRadius:   5.0,
		},
		State: agent.ParticipantState{
			DrunkennessLevel:   rand.Float64() * 20,
			RemainingBudget:    50.0,
			CurrentActivity:    "entering",
			LastActivityChange: time.Now(),
		},
	}

	return participant
}
