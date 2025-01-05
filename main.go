package main

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"math/rand"
	"simulation-soiree/source/pkg/agent"
	"simulation-soiree/source/pkg/environment"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
	"simulation-soiree/source/pkg/simulation"
	"time"
)

// Configuration constants
const (
	SIMULATION_TYPE     = "graphical" // "text" or "graphical"
	SIMULATION_DURATION = 3 * time.Minute
	UPDATE_INTERVAL     = 1 * time.Second
	ENV_WIDTH           = 100
	ENV_HEIGHT          = 100
	NUM_PARTICIPANTS    = 20
)

func main() {
	rand.Seed(time.Now().UnixNano())

	// Initialize environment
	env := setupEnvironment()

	// Create and setup agents
	participants := createParticipants(env)
	securityAgents := createSecurityAgents(env)

	// Add agents to environment
	for _, p := range participants {
		env.AddParticipant(p)
	}
	for _, s := range securityAgents {
		env.AddSecurityAgent(s)
	}

	// Create friend groups
	setupFriendGroups(env)

	if SIMULATION_TYPE == "text" {
		runTextSimulation(env)
	} else {
		runGraphicalSimulation(env)
	}

}

func setupEnvironment() *agent.Environment {
	env := agent.NewEnvironment(ENV_WIDTH, ENV_HEIGHT)

	// Setup consumables
	consumables := createConsumables()

	// Setup zones and stands
	setupZonesAndStands(env, consumables)

	return env
}

func createConsumables() map[string]*object.Consumable {
	return map[string]*object.Consumable{
		"beer": {
			Name:              "Beer",
			Price:             5.0,
			DrunkennessEffect: 5.0,
			SatietyEffect:     2.0,
		},
		"cocktail": {
			Name:              "Cocktail",
			Price:             8.0,
			DrunkennessEffect: 10.0,
			SatietyEffect:     1.0,
		},
		"shot": {
			Name:              "Shot",
			Price:             4.0,
			DrunkennessEffect: 20.0,
			SatietyEffect:     0.0,
		},
		"water": {
			Name:              "Water",
			Price:             1.0,
			DrunkennessEffect: -5.0,
			SatietyEffect:     0.0,
		},
		"snack": {
			Name:              "Snack",
			Price:             4.0,
			DrunkennessEffect: 0.0,
			SatietyEffect:     30.0,
		},
		"meal": {
			Name:              "Hot Meal",
			Price:             10.0,
			DrunkennessEffect: -5.0,
			SatietyEffect:     60.0,
		},
	}
}

func setupZonesAndStands(env *agent.Environment, consumables map[string]*object.Consumable) {
	// Create stands with different offerings
	mainBar := &object.Stand{
		Type:            object.BAR,
		ServiceCapacity: 3,
		Position:        position.Position{X: 20, Y: 20},
		Consumables:     []*object.Consumable{consumables["beer"], consumables["cocktail"], consumables["water"]},
	}

	vipBar := &object.Stand{
		Type:            object.VIP_BAR,
		ServiceCapacity: 2,
		Position:        position.Position{X: 19, Y: 19},
		Consumables:     []*object.Consumable{consumables["cocktail"], consumables["shot"]},
	}

	foodStand := &object.Stand{
		Type:            object.FOOD_STAND,
		ServiceCapacity: 4,
		Position:        position.Position{X: 21, Y: 21},
		Consumables:     []*object.Consumable{consumables["snack"], consumables["meal"]},
	}

	// Create zones
	env.AddZone(
		environment.ENTREE,
		position.Position{X: 15, Y: 33},
		20)

	env.AddZone(
		environment.SCENE,
		position.Position{X: 10, Y: 10},
		3,
	)

	barZone := env.AddZone(
		environment.BAR,
		position.Position{X: 20, Y: 20},
		3,
	)

	env.AddZone(
		environment.TOILETTES,
		position.Position{X: 30, Y: 30},
		2)

	env.AddZone(
		environment.ESPACE_DANSE,
		position.Position{X: 40, Y: 40},
		5,
	)

	// Add stands to zones
	env.AddStand(mainBar, barZone)
	env.AddStand(vipBar, barZone)
	env.AddStand(foodStand, barZone)
}

func createParticipants(env *agent.Environment) []*agent.Participant {
	participants := make([]*agent.Participant, NUM_PARTICIPANTS)

	// Personality distribution
	personalities := []agent.PersonalityType{
		agent.PARTY_LOVER,
		agent.SOCIAL,
		agent.FOODIE,
		agent.ECONOMICAL,
	}

	// Create participants with varied characteristics
	for i := 0; i < NUM_PARTICIPANTS; i++ {
		personality := personalities[i%len(personalities)]
		budget := determineInitialBudget(personality)

		participants[i] = createParticipant(
			fmt.Sprintf("%d", i), // ATTENTION fmt.Sprintf("Participant%d", i),
			env.EntrancePoint,
			personality,
			budget,
			env,
		)

		// Some participants bring drinks
		if rand.Float64() < 0.1 {
			participants[i].BroughtDrinks = append(
				participants[i].BroughtDrinks,
				*createRandomDrink(),
			)
		}
	}

	return participants
}

func createParticipant(name string, pos position.Position, personality agent.PersonalityType, budget float64, env *agent.Environment) *agent.Participant {
	// Make initial states more varied to encourage movement
	var toleranceThreshold float64
	var metabolismRate float64
	var socialRadius float64

	switch personality {
	case agent.PARTY_LOVER:
		toleranceThreshold = 20.0 // More tolerant of discomfort
		metabolismRate = 1.2      // Gets drunk/hungry faster
		socialRadius = 8.0        // Likes to be close to others
	case agent.SOCIAL:
		toleranceThreshold = 25.0
		metabolismRate = 1.0
		socialRadius = 10.0 // Largest social radius
	case agent.FOODIE:
		toleranceThreshold = 30.0
		metabolismRate = 0.8 // Slower metabolism
		socialRadius = 6.0
	case agent.ECONOMICAL:
		toleranceThreshold = 35.0 // Less tolerant
		metabolismRate = 0.9
		socialRadius = 5.0 // Prefers more personal space
	default:
		toleranceThreshold = 30.0
		metabolismRate = 1.0
		socialRadius = 7.0
	}

	return &agent.Participant{
		Agent: agent.Agent{
			ID:          name,         // ATTENTION maybe change this later
			SpriteNum:   rand.Intn(9), // ATTENTION maybe change this later
			VisionRange: 50,
			Position:    pos,
			Environment: env,
		},
		Profile: agent.ParticipantProfile{
			Personality:         personality,
			ToleranceThreshold:  toleranceThreshold,
			SocialRadius:        socialRadius,
			MetabolismRate:      metabolismRate,
			InitialBudget:       budget,
			PreferredActivities: determinePreferredActivities(personality),
		},
		State: agent.ParticipantState{
			DrunkennessLevel:   rand.Float64() * 20,
			ThirstLevel:        40 + rand.Float64()*40,
			HungerLevel:        30 + rand.Float64()*40,
			TirednessLevel:     rand.Float64() * 30,
			DanceUrge:          30 + rand.Float64()*70,
			PersonalSpaceNeed:  rand.Float64() * 20,
			SocialNeed:         40 + rand.Float64()*40,
			RemainingBudget:    budget,
			CurrentActivity:    "entering", // Track current activity
			LastActivityChange: time.Now(),
		},
		Satisfaction: agent.SatisfactionGauges{
			PhysicalComfort:    100,
			DrinkSatisfaction:  70,
			FoodSatisfaction:   80,
			MusicSatisfaction:  90,
			SocialSatisfaction: 100,
			BudgetSatisfaction: 100,
			GroupSatisfaction:  100,
			GlobalSatisfaction: 100,
		},
		LastUpdate: time.Now(),
	}
}

func determinePreferredActivities(personality agent.PersonalityType) []string {
	switch personality {
	case agent.PARTY_LOVER:
		return []string{"dance", "drink", "socialize"}
	case agent.SOCIAL:
		return []string{"socialize", "dance", "drink"}
	case agent.FOODIE:
		return []string{"eat", "drink", "socialize"}
	case agent.ECONOMICAL:
		return []string{"socialize", "rest", "eat"}
	default:
		return []string{"drink", "eat", "dance", "socialize"}
	}
}

func determineInitialBudget(personality agent.PersonalityType) float64 {
	baseBudget := 50.0
	switch personality {
	case agent.ECONOMICAL:
		return baseBudget * 0.7
	case agent.PARTY_LOVER:
		return baseBudget * 1.5
	case agent.FOODIE:
		return baseBudget * 1.2
	case agent.SOCIAL:
		return baseBudget * 1.0
	default:
		return baseBudget
	}
}

func createRandomDrink() *object.Consumable {
	drinks := []object.Consumable{
		{Name: "Beer", DrunkennessEffect: 5.0},
		{Name: "Wine", DrunkennessEffect: 10.0},
		{Name: "Vodka", DrunkennessEffect: 20.0},
	}
	randomIndex := rand.Intn(len(drinks))
	return &drinks[randomIndex]
}

func createSecurityAgents(env *agent.Environment) []*agent.SecurityAgent {
	numAgents := len(env.Zones)
	if numAgents == 0 {
		return []*agent.SecurityAgent{}
	}

	agents := make([]*agent.SecurityAgent, numAgents)

	// Create security agents for each zone
	for i := 0; i < numAgents; i++ {
		agents[i] = createSecurityAgent(env, env.Zones[i], fmt.Sprintf("%d", i)) // ATTENTION fmt.Sprintf("Zone%d", i)
	}

	return agents
}

func createSecurityAgent(env *agent.Environment, assignedZone *agent.Zone, name string) *agent.SecurityAgent {
	secAgent := &agent.SecurityAgent{
		Agent: agent.Agent{
			ID:          name,         // ATTENTION maybe change this later
			SpriteNum:   rand.Intn(9), // ATTENTION maybe change this later
			VisionRange: 100,
			Position:    assignedZone.Position,
			Environment: env,
		},
		AssignedZone:      assignedZone,
		PatrolInterval:    10 * time.Second,
		CurrentPointIndex: 0,
	}
	secAgent.InitializePatrolPoints()
	return secAgent
}

func setupFriendGroups(env *agent.Environment) {
	participants := env.AllParticipants

	// Create random groups of 2-4 people
	remaining := make([]*agent.Participant, len(participants))
	copy(remaining, participants)

	for len(remaining) >= 2 {
		groupSize := rand.Intn(3) + 2 // 2-4 people
		if groupSize > len(remaining) {
			groupSize = len(remaining)
		}

		group := &agent.FriendGroup{
			Members:      remaining[:groupSize],
			Leader:       remaining[0],
			MeetingPoint: env.Zones[0].Position,
			Activity:     agent.TOGETHER_BAR,
			State: agent.GroupState{
				CurrentActivity:    agent.TOGETHER_BAR,
				LastActivityChange: time.Now(),
				Cohesion:           1.0,
				MemberSatisfaction: make(map[*agent.Participant]float64),
			},
		}

		assignGroup(group)
		remaining = remaining[groupSize:]
	}
}

func assignGroup(group *agent.FriendGroup) {
	for _, member := range group.Members {
		member.Group = group
		member.Friends = make([]*agent.Participant, 0)
		for _, friend := range group.Members {
			if friend != member {
				member.Friends = append(member.Friends, friend)
			}
		}
	}
}

func runTextSimulation(env *agent.Environment) {
	fmt.Println("\n=== Party Simulation Start ===")

	startTime := time.Now()
	simulationTime := time.Duration(0)

	for simulationTime < SIMULATION_DURATION {
		// Run simulation cycle
		runSimulationCycle(env)

		// Print status updates
		printSimulationStatus(env)

		// Update time
		simulationTime += UPDATE_INTERVAL
		// time.Sleep(time.Second) // Slow down for demonstration
	}

	// Print final statistics
	printFinalStatistics(env, time.Since(startTime))
}

func runSimulationCycle(env *agent.Environment) {
	// Update all agents with more dynamic behavior
	for _, participant := range env.AllParticipants {
		if !participant.HasLeft() {
			// Increase needs based on personality
			switch participant.Profile.Personality {
			case agent.PARTY_LOVER:
				participant.State.DanceUrge += 5
				participant.State.SocialNeed += 3
			case agent.SOCIAL:
				participant.State.SocialNeed += 4
				if len(participant.Friends) > 0 && rand.Float64() < 0.2 {
					// Sometimes actively seek friends
					participant.State.SocialNeed = 90
				}
			case agent.FOODIE:
				participant.State.HungerLevel += 3
				if rand.Float64() < 0.1 {
					participant.State.ThirstLevel += 10
				}
			}

			// Group dynamics
			if participant.Group != nil {
				// Encourage group activities
				for _, friend := range participant.Group.Members {
					if !friend.HasLeft() && friend != participant {
						// Sync some behaviors with group
						if friend.State.DanceUrge > 80 {
							participant.State.DanceUrge += 10
						}
						if friend.State.DrunkennessLevel > participant.State.DrunkennessLevel+20 {
							participant.State.ThirstLevel += 15
						}
					}
				}
			}

			participant.RunPDACycle()

			// Post-action effects
			if participant.State.CurrentActivity == "dance" {
				participant.State.TirednessLevel += 5
				participant.State.ThirstLevel += 3
			}
			if participant.State.DrunkennessLevel > 60 {
				participant.State.ToiletNeed += 5
			}
		}
	}

	for _, security := range env.SecurityAgents {
		security.RunPDACycle()
	}

	// Update environment and zones
	env.UpdateState()
	for _, zone := range env.Zones {
		zone.UpdateState()
		zone.ProcessQueue()
	}
}

func printSimulationStatus(env *agent.Environment) {
	fmt.Printf("\n----------------------------------------\n")
	activeParticipants := 0
	avgSatisfaction := 0.0
	avgDrunkenness := 0.0

	for _, p := range env.AllParticipants {
		if !p.HasLeft() {
			activeParticipants++
			avgSatisfaction += p.Satisfaction.GlobalSatisfaction
			avgDrunkenness += p.State.DrunkennessLevel
		}
	}

	if activeParticipants > 0 {
		avgSatisfaction /= float64(activeParticipants)
		avgDrunkenness /= float64(activeParticipants)
	}

	fmt.Printf("=== Simulation Status ===\n")
	fmt.Printf("Active Participants: %d/%d\n", activeParticipants, len(env.AllParticipants))
	fmt.Printf("Average Satisfaction: %.1f%%\n", avgSatisfaction)
	fmt.Printf("Average Drunkenness: %.1f%%\n", avgDrunkenness)
	fmt.Printf("Global Crowding: %.1f%%\n", env.State.GlobalCrowding*100)
	fmt.Printf("Security Level: %.1f%%\n\n", env.State.SecurityLevel*100)

	// Print zone status
	fmt.Printf("Zone Status:\n")
	for _, zone := range env.Zones {
		fmt.Printf("%v: %d/%d (Queue: %d)\n",
			zone.Type,
			len(zone.Participants),
			zone.MaxCapacity,
			len(zone.Queue),
		)
	}
}

func printFinalStatistics(env *agent.Environment, duration time.Duration) {
	fmt.Printf("\n=== Final Simulation Statistics ===\n")
	fmt.Printf("Simulation Duration: %v\n", duration)

	// Calculate statistics
	totalInitial := len(env.AllParticipants)
	remaining := 0
	satisfiedCount := 0
	removedBySecurity := 0
	highestDrunkeness := 0.0
	mostTired := 0.0

	for _, p := range env.AllParticipants {
		if !p.HasLeft() {
			remaining++
			if p.Satisfaction.GlobalSatisfaction >= agent.SATISFACTION_THRESHOLD {
				satisfiedCount++
			}
			if p.State.DrunkennessLevel > highestDrunkeness {
				highestDrunkeness = p.State.DrunkennessLevel
			}
			if p.State.TirednessLevel > mostTired {
				mostTired = p.State.TirednessLevel
			}
		} else if p.State.DrunkennessLevel >= agent.CRITICAL_DRUNKENNESS {
			removedBySecurity++
		}
	}

	fmt.Printf("Initial Participants: %d\n", totalInitial)
	fmt.Printf("Remaining Participants: %d (%.1f%%)\n",
		remaining, float64(remaining)/float64(totalInitial)*100)
	fmt.Printf("Satisfied Participants: %d (%.1f%%)\n",
		satisfiedCount, float64(satisfiedCount)/float64(totalInitial)*100)
	fmt.Printf("Removed by Security: %d (%.1f%%)\n",
		removedBySecurity, float64(removedBySecurity)/float64(totalInitial)*100)
	fmt.Printf("Highest Drunkenness Level: %.1f%%\n", highestDrunkeness)
	fmt.Printf("Most Tired Level: %.1f%%\n", mostTired)
}

func runGraphicalSimulation(env *agent.Environment) {
	//sim := simulation.NewSimulation()
	sim := simulation.NewSimulationWithEnvironment(env)

	sim.UI = simulation.BuildUI(&sim)
	ebiten.SetTPS(5)
	ebiten.SetWindowSize(1136, 800)

	if err := ebiten.RunGame(&sim); err != nil {
		log.Fatal(err)
	}
}
