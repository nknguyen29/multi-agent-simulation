package agent

import (
	"fmt"
	"math"
	"simulation-soiree/source/pkg/environment"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
)

// PerceptionData represents what an agent can perceive in their environment
type PerceptionData struct {
	NearbyParticipants []*Participant   // Participants within vision range
	VisibleZones       []*Zone          // Zones within vision range
	NearbyStands       []*object.Stand  // Stands within vision range
	LocalCrowdDensity  float64          // Density of nearby participants
	NoiseLevel         float64          // Current noise level in the area
	VisibleSecurity    []*SecurityAgent // Security agents within vision range
}

// DecisionOutput represents the result of agent's deliberation
type DecisionOutput struct {
	SelectedAction string        // The chosen action to perform
	TargetZone     *Zone         // Target zone if movement is needed
	TargetStand    *object.Stand // Target stand if interaction is needed
	TargetAgent    *Agent        // Target agent if interaction is needed
	Urgency        float64       // Priority level of the action (0-1)
}

// Agent represents a generic agent with perception, deliberation, and action capabilities.
type Agent struct {
	VisionRange     int                  // VisionRange defines how far the agent can see
	Position        position.Position    // Position represents the current position of the agent
	LastPerception  PerceptionData       // Last perceived state of the environment
	CurrentDecision DecisionOutput       // Current decision being executed
	Environment     *Environment         // Reference to the environment
	ID              string               // Unique identifier for the agent
	SpriteNum       int                  // Sprite number for animation
	MovingDirection int                  // Direction of movement for animation
	FrameCount      int                  // Frame count for animation
	CurrentPath     []*position.Position // Current path for animation
}

// Perceive gathers information about the environment within vision range
// Parameters:
//
//	env - the environment to perceive.
//
// Returns:
//
//	A PerceptionData struct containing the perceived information.
func (a *Agent) Perceive(env *Environment) PerceptionData {
	perception := PerceptionData{}

	// Gather data about nearby entities within vision range
	for _, participant := range env.AllParticipants {
		distance := a.CalculateDistance(participant.Position)
		if distance <= float64(a.VisionRange) {
			perception.NearbyParticipants = append(perception.NearbyParticipants, participant)
		}
	}

	// Detect visible zones
	for _, zone := range env.Zones {
		distance := a.CalculateDistance(zone.Position)
		if distance <= float64(a.VisionRange) {
			perception.VisibleZones = append(perception.VisibleZones, zone)

			// Detect stands within visible zones
			for _, stand := range zone.Stands {
				perception.NearbyStands = append(perception.NearbyStands, stand)
			}
		}
	}

	// Calculate local crowd density
	perception.LocalCrowdDensity = float64(len(perception.NearbyParticipants)) /
		(math.Pi * float64(a.VisionRange*a.VisionRange))

	// Calculate noise level based on nearby participants and zones
	perception.NoiseLevel = a.calculateNoiseLevel(perception)

	// Store perception for future reference
	a.LastPerception = perception
	return perception
}

// Deliberate makes decisions based on current perceptions and internal state
// Parameters:
//
//	perception - the current perception data.
//
// Returns:
//
//	A DecisionOutput struct containing the decision made.
func (a *Agent) Deliberate(perception PerceptionData) DecisionOutput {
	// Base agent has no specific deliberation logic
	// This should be implemented by specific agent types
	return DecisionOutput{}
}

// Act executes the decided action
// Parameters:
//
//	decision - the decision to execute.
func (a *Agent) Act(decision DecisionOutput) {
	switch decision.SelectedAction {
	case "move":
		if decision.TargetZone != nil {
			a.Move(decision.TargetZone.Position)
		}
	}
}

// RunPDACycle executes one complete Perception-Deliberation-Action cycle
func (a *Agent) RunPDACycle() {
	perception := a.Perceive(a.Environment)
	decision := a.Deliberate(perception)
	a.Act(decision)
}

// Move updates the agent's position to a new position
// Parameters:
//
//	newPosition - the new position to move to.
func (a *Agent) Move(newPosition position.Position) {
	a.Position = newPosition
}

// CalculateDistance calculates the Euclidean distance between positions
// Parameters:
//
//	other - the position to calculate the distance to.
//
// Returns:
//
//	The Euclidean distance as a float64.
func (a *Agent) CalculateDistance(other position.Position) float64 {
	dx := float64(a.Position.X - other.X)
	dy := float64(a.Position.Y - other.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

// calculateNoiseLevel estimates noise level based on nearby entities
// Parameters:
//
//	perception - the current perception data.
//
// Returns:
//
//	The estimated noise level as a float64.
func (a *Agent) calculateNoiseLevel(perception PerceptionData) float64 {
	baseNoise := 0.1 // Ambient noise

	// Add noise from nearby participants
	participantNoise := float64(len(perception.NearbyParticipants)) * 0.1

	// Add noise from visible zones (especially dance zones)
	for _, zone := range perception.VisibleZones {
		if zone.Type == environment.ESPACE_DANSE {
			participantNoise *= 1.5
		}
	}

	return math.Min(1.0, baseNoise+participantNoise)
}

// String returns a string representation of the agent
// Returns:
//
//	A string describing the agent's vision range and position.
func (a Agent) String() string {
	return fmt.Sprintf("Agent{VisionRange: %d, Position: %v}", a.VisionRange, a.Position)
}
