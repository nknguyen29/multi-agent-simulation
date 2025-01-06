package agent

import (
	"simulation-soiree/source/pkg/environment"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
	"time"
)

// EnvironmentState represents the current state of the environment
type EnvironmentState struct {
	Time           time.Time // The current time in the simulation
	GlobalNoise    float64   // The global noise level in the environment
	GlobalCrowding float64   // The global crowding level in the environment
	SecurityLevel  float64   // The security level in the environment
	IncidentCount  int       // The number of incidents in the environment
}

// Environment represents the entire simulation environment
type Environment struct {
	// Core components
	Zones           []*Zone                  // List of zones in the environment
	AllParticipants []*Participant           // List of all participants in the environment
	SecurityAgents  []*SecurityAgent         // List of security agents in the environment
	Stands          map[string]*object.Stand // Map of stands in the environment

	// Environment state
	State EnvironmentState // The current state of the environment

	// Boundaries
	Width         int               // The width of the environment
	Height        int               // The height of the environment
	EntrancePoint position.Position // The entrance point of the environment
}

// NewEnvironment creates a new environment with the specified dimensions
// Parameters:
//
//	width - the width of the environment
//	height - the height of the environment
//
// Returns:
//
//	A pointer to the newly created Environment
func NewEnvironment(width, height int) *Environment {
	return &Environment{
		Width:           width,
		Height:          height,
		EntrancePoint:   position.Position{X: 15, Y: 33},
		Zones:           make([]*Zone, 0),
		AllParticipants: make([]*Participant, 0),
		SecurityAgents:  make([]*SecurityAgent, 0),
		Stands:          make(map[string]*object.Stand),
		State: EnvironmentState{
			Time:          time.Now(),
			SecurityLevel: 1.0,
		},
	}
}

// AddZone adds a new zone to the environment
// Parameters:
//
//	zoneType - the type of the zone
//	pos - the position of the zone
//	capacity - the maximum capacity of the zone
//
// Returns:
//
//	A pointer to the newly added Zone
func (e *Environment) AddZone(zoneType environment.TypeZone, pos position.Position, capacity int) *Zone {
	zone := &Zone{
		Type:        zoneType,
		MaxCapacity: capacity,
		Position:    pos,
		State:       ZoneState{},
	}
	e.Zones = append(e.Zones, zone)
	return zone
}

// AddParticipant adds a new participant to the environment
// Parameters:
//
//	p - the participant to add
func (e *Environment) AddParticipant(p *Participant) {
	e.AllParticipants = append(e.AllParticipants, p)
}

// AddSecurityAgent adds a new security agent to the environment
// Parameters:
//
//	s - the security agent to add
func (e *Environment) AddSecurityAgent(s *SecurityAgent) {
	e.SecurityAgents = append(e.SecurityAgents, s)
}

// AddStand adds a new stand to the environment and assigns it to a zone
// Parameters:
//
//	stand - the stand to add
//	zone - the zone to assign the stand to
func (e *Environment) AddStand(stand *object.Stand, zone *Zone) {
	e.Stands[string(stand.Type)] = stand
	if zone != nil {
		zone.Stands = append(zone.Stands, stand)
	}
}

// GetZoneAt returns the zone at the specified position, if any
// Parameters:
//
//	pos - the position to check
//
// Returns:
//
//	A pointer to the Zone at the specified position, or nil if no zone is found
func (e *Environment) GetZoneAt(pos position.Position) *Zone {
	for _, zone := range e.Zones {
		// Check if position is within zone boundaries
		// Assuming zones are rectangular areas with the position at the center
		zoneWidth := 4 // Adjust these values based on zone sizes
		zoneHeight := 4

		minX := zone.Position.X - zoneWidth/2
		maxX := zone.Position.X + zoneWidth/2
		minY := zone.Position.Y - zoneHeight/2
		maxY := zone.Position.Y + zoneHeight/2

		if pos.X >= minX && pos.X <= maxX && pos.Y >= minY && pos.Y <= maxY {
			return zone
		}
	}
	return nil
}

// GetZoneByType returns the first zone of the specified type
// Parameters:
//
//	zoneType - the type of the zone to find
//
// Returns:
//
//	A pointer to the first Zone of the specified type, or nil if no zone is found
func (e *Environment) GetZoneByType(zoneType environment.TypeZone) *Zone {
	for _, zone := range e.Zones {
		if zone.Type == zoneType {
			return zone
		}
	}
	return nil
}

// UpdateState updates the global environment state
func (e *Environment) UpdateState() {
	e.State.Time = time.Now()

	// Calculate global crowding
	totalCapacity := 0
	totalOccupancy := 0
	for _, zone := range e.Zones {
		totalCapacity += zone.MaxCapacity
		totalOccupancy += len(zone.Participants)
	}
	if totalCapacity > 0 {
		e.State.GlobalCrowding = float64(totalOccupancy) / float64(totalCapacity)
	}

	// Calculate global noise level based on zones and participants
	var noiseLevel float64
	for _, zone := range e.Zones {
		switch zone.Type {
		case environment.ESPACE_DANSE:
			noiseLevel += float64(len(zone.Participants)) * 0.1
		case environment.BAR:
			noiseLevel += float64(len(zone.Participants)) * 0.05
		}
	}
	e.State.GlobalNoise = min(1.0, noiseLevel)

	// Update security level based on incidents and security agent coverage
	securityCoverage := float64(len(e.SecurityAgents)) / float64(len(e.Zones))
	e.State.SecurityLevel = (1.0 + securityCoverage) / (1.0 + float64(e.State.IncidentCount)*0.1)
}

// RemoveParticipant removes a participant from the environment
// Parameters:
//
//	p - the participant to remove
func (e *Environment) RemoveParticipant(p *Participant) {
	for i, participant := range e.AllParticipants {
		if participant == p {
			e.AllParticipants = append(e.AllParticipants[:i], e.AllParticipants[i+1:]...)
			break
		}
	}
}

// Helper functions

// abs returns the absolute value of an integer
// Parameters:
//
//	x - the integer to get the absolute value of
//
// Returns:
//
//	The absolute value of the integer
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// min returns the minimum of two float64 values
// Parameters:
//
//	a - the first float64 value
//	b - the second float64 value
//
// Returns:
//
//	The minimum of the two float64 values
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
