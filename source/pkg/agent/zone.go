package agent

import (
	"fmt"
	"simulation-soiree/source/pkg/environnement"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
)

type Zone struct {
	Type         environnement.TypeZone
	MaxCapacity  int
	Stands       []*object.Stand // Using the correct package
	Participants []*Participant
	Position     position.Position
}

// Zone methods
func (z *Zone) AddParticipant(p *Participant) bool {
	if len(z.Participants) < z.MaxCapacity {
		z.Participants = append(z.Participants, p)
		return true
	}
	return false
}

func (z *Zone) RemoveParticipant(p *Participant) {
	for i, participant := range z.Participants {
		if participant == p {
			z.Participants = append(z.Participants[:i], z.Participants[i+1:]...)
			break
		}
	}
}

func (z *Zone) IsFull() bool {
	return len(z.Participants) >= z.MaxCapacity
}

func (z Zone) String() string {
	return fmt.Sprintf("Zone{Type: %v, MaxCapacity: %d, Stands: %d, Participants: %d, Position: %v}",
		z.Type, z.MaxCapacity, len(z.Stands), len(z.Participants), z.Position)
}
