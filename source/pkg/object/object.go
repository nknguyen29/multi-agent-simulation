package object

import (
	"fmt"
	"simulation-soiree/source/pkg/position"
)

// Consumable (e.g., food, drink)
type Consumable struct {
	Name              string
	Price             float64
	DrunkennessEffect float64
	SatietyEffect     float64
}

// Stand definition
type Stand struct {
	Type            string
	Price           float64
	ServiceCapacity int
	Position        position.Position
}

func (s Stand) String() string {
	return fmt.Sprintf("Stand{Type: %s, Price: %.2f, ServiceCapacity: %d, Position: %s}",
		s.Type, s.Price, s.ServiceCapacity, s.Position)
}
