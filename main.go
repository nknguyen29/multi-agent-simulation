package main

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"math"
	"simulation-soiree/source/pkg/agent"
	"simulation-soiree/source/pkg/environnement"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
	"simulation-soiree/source/pkg/simulation"
	"time"
)

func main() {
	// Initialize different zones' positions
	barPos := position.Position{X: 10, Y: 20}
	danceFloorPos := position.Position{X: 30, Y: 30}
	toiletsPos := position.Position{X: 50, Y: 10}
	entrancePos := position.Position{X: 0, Y: 0}

	// Create consumables
	beer := object.Consumable{
		Name:              "Beer",
		Price:             5.0,
		DrunkennessEffect: 15.0,
		SatietyEffect:     2.0,
	}

	cocktail := object.Consumable{
		Name:              "Cocktail",
		Price:             8.0,
		DrunkennessEffect: 20.0,
		SatietyEffect:     1.0,
	}

	food := object.Consumable{
		Name:              "Snack",
		Price:             4.0,
		DrunkennessEffect: 0.0,
		SatietyEffect:     30.0,
	}

	// Initialize stands
	stands := map[string]*object.Stand{
		"bar": {
			Type:            "Bar",
			Price:           5.0,
			ServiceCapacity: 3,
			Position:        barPos,
		},
		"vip_bar": {
			Type:            "VIP Bar",
			Price:           8.0,
			ServiceCapacity: 2,
			Position:        barPos,
		},
		"food": {
			Type:            "Food Stand",
			Price:           4.0,
			ServiceCapacity: 4,
			Position:        barPos,
		},
	}

	// Create participants with different personalities
	partyLover := createParticipant("PartyLover", entrancePos, agent.PARTY_LOVER, 100.0, []object.Consumable{beer})
	social := createParticipant("Social", entrancePos, agent.SOCIAL, 80.0, []object.Consumable{})
	foodie := createParticipant("Foodie", entrancePos, agent.FOODIE, 60.0, []object.Consumable{})
	economical := createParticipant("Economical", entrancePos, agent.ECONOMICAL, 40.0, []object.Consumable{cocktail})

	// Create friend groups
	partyGroup := &agent.FriendGroup{
		Members:      []*agent.Participant{partyLover, social},
		Leader:       partyLover,
		MeetingPoint: barPos,
		Activity:     agent.TOGETHER_BAR,
	}

	budgetGroup := &agent.FriendGroup{
		Members:      []*agent.Participant{foodie, economical},
		Leader:       economical,
		MeetingPoint: barPos,
		Activity:     agent.TOGETHER_REST,
	}

	// Assign groups to participants
	assignGroup(partyGroup)
	assignGroup(budgetGroup)

	// Initialize zones
	barZone := &agent.Zone{
		Type:        environnement.BAR,
		MaxCapacity: 50,
		Stands:      []*object.Stand{stands["bar"], stands["vip_bar"]},
		Position:    barPos,
	}

	danceZone := &agent.Zone{
		Type:        environnement.ESPACE_DANSE,
		MaxCapacity: 100,
		Position:    danceFloorPos,
	}

	toiletsZone := &agent.Zone{
		Type:        environnement.TOILETTES,
		MaxCapacity: 5,
		Position:    toiletsPos,
	}

	// Initialize security
	security := agent.SecurityAgent{
		Agent: agent.Agent{
			VisionRange: 100,
			Position:    entrancePos,
		},
		AssignedZone:      barZone,
		PatrolInterval:    time.Second * 30,
		CurrentPointIndex: 0,
	}

	// Simulation demonstration
	fmt.Println("\n=== Party Simulation Start ===")

	// Initial status
	fmt.Println("\nInitial Participants Status:")
	printParticipantsStatus([]*agent.Participant{partyLover, social, foodie, economical})

	// Simulation demonstration
	fmt.Println("\n=== Party Simulation Start ===")

	// Initial status
	fmt.Println("\nInitial Zone Status:")
	printZoneStatus("Bar", barZone)
	printZoneStatus("Dance Floor", danceZone)
	printZoneStatus("Toilets", toiletsZone)

	// Add all participants to bar initially
	for _, p := range []*agent.Participant{partyLover, social, foodie, economical} {
		barZone.AddParticipant(p)
	}

	// Simulate 1 hour of party time in 6 10-minute intervals
	for i := 1; i <= 6; i++ {
		fmt.Printf("\n=== Time Period %d (10 minutes passed) ===\n", i)

		// Update all participants
		timeElapsed := time.Minute * 10
		updateParticipants([]*agent.Participant{partyLover, social, foodie, economical}, timeElapsed)

		// Simulate activities and zone movements
		for _, p := range []*agent.Participant{partyLover, social, foodie, economical} {
			if !p.HasLeft() {
				simulateActivities(p, beer, cocktail, food)
				handleZoneEffects(p, barZone, danceZone, toiletsZone)
			}
		}

		// Security checks in all zones
		security.MonitorZone()

		// Print updated status
		fmt.Println("\nZone Status:")
		printZoneStatus("Bar", barZone)
		printZoneStatus("Dance Floor", danceZone)
		printZoneStatus("Toilets", toiletsZone)

		fmt.Println("\nParticipant Status:")
		printParticipantsStatus([]*agent.Participant{partyLover, social, foodie, economical})
	}

	// Initialize simulation for graphical display
	sim := simulation.NewSimulation()
	ebiten.SetTPS(10)
	ebiten.SetWindowSize(800, 800)

	if err := ebiten.RunGame(&sim); err != nil {
		log.Fatal(err)
	}
}

// Helper function to create a participant
func createParticipant(name string, pos position.Position, personality agent.PersonalityType, budget float64, drinks []object.Consumable) *agent.Participant {
	return &agent.Participant{
		Agent: agent.Agent{
			VisionRange: 50,
			Position:    pos,
		},
		Profile: agent.ParticipantProfile{
			Personality:        personality,
			ToleranceThreshold: 30.0,
			SocialRadius:       5.0,
			MetabolismRate:     1.0,
			InitialBudget:      budget,
		},
		State: agent.ParticipantState{
			DrunkennessLevel:  0,
			ThirstLevel:       30,
			HungerLevel:       20,
			TirednessLevel:    0,
			DanceUrge:         40,
			PersonalSpaceNeed: 10,
			SocialNeed:        30,
			RemainingBudget:   budget,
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
		BroughtDrinks: drinks,
		LastUpdate:    time.Now(),
	}
}

// Helper function to assign group and update friend relationships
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

// Helper function to update all participants
func updateParticipants(participants []*agent.Participant, dt time.Duration) {
	for _, p := range participants {
		if !p.HasLeft() {
			p.UpdateState(dt)
			p.FollowGroupActivity()
		}
	}
}

// Helper function to simulate activities based on personality
func simulateActivities(p *agent.Participant, beer, cocktail, food object.Consumable) {
	if p.HasLeft() {
		return
	}

	switch p.Profile.Personality {
	case agent.PARTY_LOVER:
		if p.State.ThirstLevel > 60 && p.State.RemainingBudget >= beer.Price {
			p.Consume(beer)
		}
	case agent.SOCIAL:
		if p.State.ThirstLevel > 50 && p.State.RemainingBudget >= cocktail.Price {
			p.Consume(cocktail)
		}
	case agent.FOODIE:
		if p.State.HungerLevel > 40 && p.State.RemainingBudget >= food.Price {
			p.Consume(food)
		}
	case agent.ECONOMICAL:
		if p.State.ThirstLevel > 70 && p.State.RemainingBudget >= beer.Price {
			p.Consume(beer)
		}
	}

	if p.State.ToiletNeed > 80 {
		p.UseToilet()
	}
}

// Helper function to handle zone transitions and effects
func handleZoneEffects(p *agent.Participant, barZone, danceZone, toiletsZone *agent.Zone) {
	currentZone := findParticipantZone(p, []*agent.Zone{barZone, danceZone, toiletsZone})

	// Handle zone transitions based on needs and personality
	switch {
	case p.State.ToiletNeed > 80:
		// Move to toilets if needed
		if currentZone != toiletsZone {
			moveToZone(p, currentZone, toiletsZone)
		}

	case p.State.DanceUrge > 70:
		// Move to dance floor if wanting to dance
		if currentZone != danceZone {
			moveToZone(p, currentZone, danceZone)
		}
		p.State.TirednessLevel += 5 // Dancing increases tiredness

	case p.State.ThirstLevel > 60 || p.State.HungerLevel > 60:
		// Move to bar for drinks/food
		if currentZone != barZone {
			moveToZone(p, currentZone, barZone)
		}
	}

	// Apply zone-specific effects
	if currentZone != nil {
		switch currentZone.Type {
		case environnement.ESPACE_DANSE:
			p.State.DanceUrge = math.Max(0, p.State.DanceUrge-10)
			p.State.TirednessLevel += 2
			p.State.ThirstLevel += 1
			p.Satisfaction.MusicSatisfaction += 5

		case environnement.BAR:
			p.State.SocialNeed = math.Max(0, p.State.SocialNeed-2)
			p.Satisfaction.SocialSatisfaction += 2

		case environnement.TOILETTES:
			if p.State.ToiletNeed > 80 {
				p.UseToilet()
				moveToZone(p, toiletsZone, barZone) // Return to bar after using toilet
			}
		}
	}
}

// Helper function to find which zone a participant is in
func findParticipantZone(p *agent.Participant, zones []*agent.Zone) *agent.Zone {
	for _, zone := range zones {
		for _, participant := range zone.Participants {
			if participant == p {
				return zone
			}
		}
	}
	return nil
}

// Helper function to move participant between zones
func moveToZone(p *agent.Participant, fromZone, toZone *agent.Zone) {
	if fromZone != nil {
		fromZone.RemoveParticipant(p)
	}
	if toZone != nil && !toZone.IsFull() {
		success := toZone.AddParticipant(p)
		if success {
			p.Move(toZone.Position)
		}
	}
}

// Helper function to print status of all participants
func printParticipantsStatus(participants []*agent.Participant) {
	for _, p := range participants {
		fmt.Printf("\n%s (%s):\n", p.Profile.Personality, p.HasLeft())
		fmt.Printf("  Drunkenness: %.1f, Thirst: %.1f, Hunger: %.1f\n",
			p.State.DrunkennessLevel, p.State.ThirstLevel, p.State.HungerLevel)
		fmt.Printf("  Budget: %.1f, Satisfaction: %.1f%%\n",
			p.State.RemainingBudget, p.Satisfaction.GlobalSatisfaction)
		if p.HasLeft() {
			fmt.Println("  Status: Has left the party")
		}
	}
}

// Helper function to print detailed zone status
func printZoneStatus(name string, z *agent.Zone) {
	fmt.Printf("\n%s Zone Status:\n", name)
	fmt.Printf("  Type: %v\n", z.Type)
	fmt.Printf("  Occupancy: %d/%d\n", len(z.Participants), z.MaxCapacity)

	if len(z.Stands) > 0 {
		fmt.Println("  Stands:")
		for _, stand := range z.Stands {
			fmt.Printf("    - %s (Price: %.2f, Capacity: %d)\n",
				stand.Type, stand.Price, stand.ServiceCapacity)
		}
	}

	if len(z.Participants) > 0 {
		fmt.Println("  Current Participants:")
		for _, p := range z.Participants {
			fmt.Printf("    - %s (Satisfaction: %.1f%%)\n",
				p.Profile.Personality, p.Satisfaction.GlobalSatisfaction)
		}
	}

	fmt.Printf("  Location: %v\n", z.Position)
}
