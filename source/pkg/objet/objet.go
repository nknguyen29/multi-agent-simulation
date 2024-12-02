package objet

import (
	"fmt"
	"simulation-soiree/source/pkg/position"
)

// Consommable (ex. nourriture, boisson)
type Consommable struct {
	Nom          string
	Prix         float64
	EnvieIvresse float64
	EnvieSatiete float64
}

// Définition d'un stand
type Stand struct {
	Type            string
	Prix            float64
	CapaciteService int
	Position        position.Position
}

func (s Stand) String() string {
	return fmt.Sprintf("Stand{Type: %s, Prix: %.2f, CapaciteService: %d, Position: %s}", s.Type, s.Prix, s.CapaciteService, s.Position)
}
