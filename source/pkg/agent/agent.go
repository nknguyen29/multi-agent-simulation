package agent

import (
	"fmt"
	"math"
	"simulation-soiree/source/pkg/position"
)

// Generic Agent
type Agent struct {
	VisionRange int
	Position    position.Position
}

// Agent methods
func (a *Agent) Move(newPosition position.Position) {
	a.Position = newPosition
}

func (a *Agent) CalculateDistance(other position.Position) float64 {
	dx := float64(a.Position.X - other.X)
	dy := float64(a.Position.Y - other.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

func (a Agent) String() string {
	return fmt.Sprintf("Agent{VisionRange: %d, Position: %v}", a.VisionRange, a.Position)
}
