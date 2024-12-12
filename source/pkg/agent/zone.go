package agent

import (
	"fmt"
	"simulation-soiree/source/pkg/environnement"
	"simulation-soiree/source/pkg/objet"
	"simulation-soiree/source/pkg/position"
)

// Zone
type Zone struct {
	Type         environnement.TypeZone
	CapaciteMax  int
	Stands       []*objet.Stand
	Participants []*Participant
	Position     position.Position
}

// Méthodes de la Zone
func (z *Zone) AjouterParticipant(p *Participant) bool {
	if len(z.Participants) < z.CapaciteMax {
		z.Participants = append(z.Participants, p)
		return true
	}
	return false
}

func (z *Zone) RetirerParticipant(p *Participant) {
	for i, participant := range z.Participants {
		if participant == p {
			z.Participants = append(z.Participants[:i], z.Participants[i+1:]...)
			break
		}
	}
}

func (z *Zone) EstPleine() bool {
	return len(z.Participants) >= z.CapaciteMax
}

func (z Zone) String() string {
	return fmt.Sprintf("Zone{Type: %v, CapaciteMax: %d, Stands: %d, Participants: %d, Position: %v}",
		z.Type, z.CapaciteMax, len(z.Stands), len(z.Participants), z.Position)
}
