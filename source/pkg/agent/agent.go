package agent

import (
	"fmt"
	"math"
	"simulation-soiree/source/pkg/position"
)

// Agent represents a generic agent with a vision range and a position.
type Agent struct {
	VisionRange int               // VisionRange defines how far the agent can see.
	Position    position.Position // Position represents the current position of the agent.
}

// Move updates the agent's position to a new position.
// Parameters:
//
//	newPosition - the new position to move the agent to.
func (a *Agent) Move(newPosition position.Position) {
	a.Position = newPosition
}

// CalculateDistance calculates the Euclidean distance between the agent's position and another position.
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

// String returns a string representation of the agent.
// Returns:
//
//	A string describing the agent's vision range and position.
func (a Agent) String() string {
	return fmt.Sprintf("Agent{VisionRange: %d, Position: %v}", a.VisionRange, a.Position)
}
