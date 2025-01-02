package agent

import (
	"fmt"
	"simulation-soiree/source/pkg/environnement"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
)

// Zone represents an area in the simulation with a specific type, capacity, stands, participants, and position.
type Zone struct {
	Type         environnement.TypeZone // Type of the zone.
	MaxCapacity  int                    // Maximum number of participants the zone can hold.
	Stands       []*object.Stand        // List of stands in the zone.
	Participants []*Participant         // List of participants currently in the zone.
	Position     position.Position      // Position of the zone.
}

// AddParticipant adds a participant to the zone if it is not full.
// Parameters:
//
//	p - the participant to add.
//
// Returns:
//
//	true if the participant was added, false if the zone is full.
func (z *Zone) AddParticipant(p *Participant) bool {
	if len(z.Participants) < z.MaxCapacity {
		z.Participants = append(z.Participants, p)
		return true
	}
	return false
}

// RemoveParticipant removes a participant from the zone.
// Parameters:
//
//	p - the participant to remove.
func (z *Zone) RemoveParticipant(p *Participant) {
	for i, participant := range z.Participants {
		if participant == p {
			z.Participants = append(z.Participants[:i], z.Participants[i+1:]...)
			break
		}
	}
}

// IsFull checks if the zone has reached its maximum capacity.
// Returns:
//
//	true if the zone is full, false otherwise.
func (z *Zone) IsFull() bool {
	return len(z.Participants) >= z.MaxCapacity
}

// String returns a string representation of the zone.
// Returns:
//
//	A string describing the zone's type, maximum capacity, number of stands, number of participants, and position.
func (z Zone) String() string {
	return fmt.Sprintf("Zone{Type: %v, MaxCapacity: %d, Stands: %d, Participants: %d, Position: %v}",
		z.Type, z.MaxCapacity, len(z.Stands), len(z.Participants), z.Position)
}
