package agent

import (
	"fmt"
	"simulation-soiree/source/pkg/environment"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
	"time"
)

// ZoneState tracks the current state of a zone
type ZoneState struct {
	CurrentOccupancy  int       // Current number of participants
	CrowdingLevel     float64   // How crowded the zone is (0-1)
	NoiseLevel        float64   // Current noise level (0-1)
	LastIncident      time.Time // Time of last security incident
	ActivityLevel     float64   // How active the zone is (0-1)
	QueueLength       int       // Number of participants waiting to enter
	ServiceEfficiency float64   // How efficiently stands are serving (0-1)
}

// Zone represents an area in the simulation with a specific type, capacity, stands, participants, and position.
type Zone struct {
	Type         environment.TypeZone // Type of the zone
	MaxCapacity  int                  // Maximum number of participants the zone can hold
	Stands       []*object.Stand      // List of stands in the zone
	Participants []*Participant       // List of participants currently in the zone
	Position     position.Position    // Position of the zone
	State        ZoneState            // Current state of the zone
	Queue        []*Participant       // Queue of participants waiting to enter
}

// UpdateState updates the zone's state based on current conditions
func (z *Zone) UpdateState() {
	z.State.CurrentOccupancy = len(z.Participants)
	z.State.CrowdingLevel = float64(z.State.CurrentOccupancy) / float64(z.MaxCapacity)
	z.State.QueueLength = len(z.Queue)

	// Calculate activity level based on participant states
	totalActivity := 0.0
	for _, p := range z.Participants {
		switch z.Type {
		case environment.ESPACE_DANSE:
			totalActivity += p.State.DanceUrge / 100.0
		case environment.BAR:
			totalActivity += p.State.ThirstLevel / 100.0
		}
	}

	if len(z.Participants) > 0 {
		z.State.ActivityLevel = totalActivity / float64(len(z.Participants))
	}

	// Calculate service efficiency for zones with stands
	if len(z.Stands) > 0 {
		totalEfficiency := 0.0
		for _, stand := range z.Stands {
			served := 0
			for _, p := range z.Participants {
				if p.State.CurrentActivity == "consuming" &&
					p.CalculateDistance(stand.Position) <= INTERACTION_DISTANCE {
					served++
				}
			}
			efficiency := float64(served) / float64(stand.ServiceCapacity)
			totalEfficiency += efficiency
		}
		z.State.ServiceEfficiency = totalEfficiency / float64(len(z.Stands))
	}
}

// AddParticipant adds a participant to the zone if it is not full
// Update zone management to maintain proper participant tracking
func (z *Zone) AddParticipant(p *Participant) bool {
	// Check if participant is already in this zone
	for _, existing := range z.Participants {
		if existing == p {
			return true // Already here
		}
	}

	if len(z.Participants) < z.MaxCapacity {
		z.Participants = append(z.Participants, p)
		z.UpdateState()

		// Update participant's current activity if appropriate TODO should or not ?
		switch z.Type {
		case environment.ESPACE_DANSE:
			p.State.CurrentActivity = "dancing"
		case environment.BAR:
			p.State.CurrentActivity = "drinking"
		case environment.TOILETTES:
			p.State.CurrentActivity = "using_toilet"
		}

		return true
	}

	// Only add to queue if not already in it
	inQueue := false
	for _, queued := range z.Queue {
		if queued == p {
			inQueue = true
			break
		}
	}
	if !inQueue {
		z.Queue = append(z.Queue, p)
	}
	return false
}

// RemoveParticipant removes a participant from the zone
func (z *Zone) RemoveParticipant(p *Participant) {
	for i, participant := range z.Participants {
		if participant == p {
			z.Participants = append(z.Participants[:i], z.Participants[i+1:]...)
			z.UpdateState()

			// Check queue and admit next participant if possible
			if len(z.Queue) > 0 {
				nextParticipant := z.Queue[0]
				z.Queue = z.Queue[1:]
				z.AddParticipant(nextParticipant)
			}
			break
		}
	}
}

// ProcessQueue attempts to admit participants from the queue
func (z *Zone) ProcessQueue() {
	if len(z.Queue) == 0 || z.IsFull() {
		return
	}

	admittedCount := 0
	maxToAdmit := z.MaxCapacity - len(z.Participants)

	for i := 0; i < len(z.Queue) && admittedCount < maxToAdmit; i++ {
		participant := z.Queue[i]
		z.Queue = append(z.Queue[:i], z.Queue[i+1:]...)
		z.AddParticipant(participant)
		admittedCount++
		i-- // Adjust index since we removed an element
	}
}

// IsFull checks if the zone has reached its maximum capacity
func (z *Zone) IsFull() bool {
	return len(z.Participants) >= z.MaxCapacity
}

// GetNearbyParticipants returns all participants within a given radius
func (z *Zone) GetNearbyParticipants(center position.Position, radius float64) []*Participant {
	var nearby []*Participant
	for _, p := range z.Participants {
		dx := float64(center.X - p.Position.X)
		dy := float64(center.Y - p.Position.Y)
		distance := float64(dx*dx + dy*dy)
		if distance <= radius*radius {
			nearby = append(nearby, p)
		}
	}
	return nearby
}

// GetClosestStand returns the closest stand of a given type to a position
func (z *Zone) GetClosestStand(pos position.Position, standType string) *object.Stand {
	var closest *object.Stand
	minDistance := float64(^uint(0) >> 1) // Max float64

	for _, stand := range z.Stands {
		if string(stand.Type) == standType {
			dx := float64(pos.X - stand.Position.X)
			dy := float64(pos.Y - stand.Position.Y)
			distance := dx*dx + dy*dy
			if distance < minDistance {
				minDistance = distance
				closest = stand
			}
		}
	}

	return closest
}

func (z Zone) String() string {
	return fmt.Sprintf("Zone{Type: %v, MaxCapacity: %d, Current: %d, Queue: %d, Stands: %d, Position: %v}",
		z.Type, z.MaxCapacity, len(z.Participants), len(z.Queue), len(z.Stands), z.Position)
}
