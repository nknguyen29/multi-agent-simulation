package objet

import (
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
