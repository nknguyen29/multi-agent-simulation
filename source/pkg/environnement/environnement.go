package environnement

import "simulation-soiree/source/pkg/objet"

// Définition des types pour les zones
type TypeZone string

const (
	ENTREE       TypeZone = "ENTREE"
	SCENE        TypeZone = "SCENE"
	BAR          TypeZone = "BAR"
	TOILETTES    TypeZone = "TOILETTES"
	ESPACE_DANSE TypeZone = "ESPACE_DANSE"
)

// Position dans l'environnement
type Position struct {
	X int
	Y int
}

func (p *Position) Deplacer(dx, dy int) {
	p.X += dx
	p.Y += dy
}

// Définition des zones
type Zone struct {
	Type         TypeZone
	CapaciteMax  int
	Stands       []*objet.Stand
	Participants []*objet.Participant
	Position     Position
}

func (z *Zone) AjouterParticipant(p *objet.Participant) bool {
	if len(z.Participants) < z.CapaciteMax {
		z.Participants = append(z.Participants, p)
		return true
	}
	return false
}

func (z *Zone) RetirerParticipant(p *objet.Participant) {
	for i, part := range z.Participants {
		if part == p {
			z.Participants = append(z.Participants[:i], z.Participants[i+1:]...)
			break
		}
	}
}

func (z *Zone) AjouterStand(s *objet.Stand) {
	z.Stands = append(z.Stands, s)
}

func (z *Zone) EstPleine() bool {
	return len(z.Participants) >= z.CapaciteMax
}

func (z *Zone) GetCapaciteCourante() int {
	return len(z.Participants)
}
