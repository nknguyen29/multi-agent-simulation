package agent

import (
	"fmt"
	"math"
	"simulation-soiree/source/pkg/position"
)

// Agent générique
type Agent struct {
	ChampVision int
	Position    position.Position
}

// Méthodes de l'Agent
func (a *Agent) Deplacer(newPosition position.Position) {
	a.Position = newPosition
}

func (a *Agent) CalculerDistance(other position.Position) float64 {
	dx := float64(a.Position.X - other.X)
	dy := float64(a.Position.Y - other.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

// Méthodes String pour l'affichage
func (a Agent) String() string {
	return fmt.Sprintf("Agent{ChampVision: %d, Position: %v}", a.ChampVision, a.Position)
}
