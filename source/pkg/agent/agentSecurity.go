package agent

import (
	"fmt"
	"math"
	"simulation-soiree/source/pkg/position"
	"time"
)

// SecurityAgent represents a security agent with patrol capabilities.
type SecurityAgent struct {
	Agent
	AssignedZone      *Zone         // AssignedZone is the zone assigned to the security agent.
	LastPatrol        time.Time     // LastPatrol is the time when the last patrol was conducted.
	PatrolInterval    time.Duration // PatrolInterval is the duration between patrols.
	PatrolPoints      []PatrolPoint // PatrolPoints are the points the agent will patrol.
	CurrentPointIndex int           // CurrentPointIndex is the index of the current patrol point.
}

// initializePatrolPoints initializes the patrol points for the security agent.
func (sa *SecurityAgent) initializePatrolPoints() {
	zoneCenter := sa.AssignedZone.Position

	sa.PatrolPoints = []PatrolPoint{
		{
			Position: position.Position{X: zoneCenter.X - PATROL_RADIUS, Y: zoneCenter.Y - PATROL_RADIUS},
			WaitTime: 5 * time.Second,
		},
		{
			Position: position.Position{X: zoneCenter.X + PATROL_RADIUS, Y: zoneCenter.Y - PATROL_RADIUS},
			WaitTime: 5 * time.Second,
		},
		{
			Position: position.Position{X: zoneCenter.X + PATROL_RADIUS, Y: zoneCenter.Y + PATROL_RADIUS},
			WaitTime: 5 * time.Second,
		},
		{
			Position: position.Position{X: zoneCenter.X - PATROL_RADIUS, Y: zoneCenter.Y + PATROL_RADIUS},
			WaitTime: 5 * time.Second,
		},
	}
}

// Patrol performs the patrol operation for the security agent.
func (sa *SecurityAgent) Patrol() {
	if len(sa.PatrolPoints) == 0 {
		sa.initializePatrolPoints()
	}

	targetPoint := sa.PatrolPoints[sa.CurrentPointIndex]

	dx := targetPoint.Position.X - sa.Position.X
	dy := targetPoint.Position.Y - sa.Position.Y
	distance := math.Sqrt(float64(dx*dx + dy*dy))

	if distance < MOVEMENT_SPEED {
		sa.CurrentPointIndex = (sa.CurrentPointIndex + 1) % len(sa.PatrolPoints)
		time.Sleep(targetPoint.WaitTime)
	} else {
		newX := sa.Position.X + int(float64(dx)/distance*MOVEMENT_SPEED)
		newY := sa.Position.Y + int(float64(dy)/distance*MOVEMENT_SPEED)
		sa.Position = position.Position{X: newX, Y: newY}
	}

	sa.checkNearbyParticipants()
}

// checkNearbyParticipants checks for participants near the security agent and removes them if necessary.
func (sa *SecurityAgent) checkNearbyParticipants() {
	for _, participant := range sa.AssignedZone.Participants {
		distance := sa.CalculateDistance(participant.Position)
		if distance <= float64(sa.VisionRange) {
			if participant.State.DrunkennessLevel > CRITICAL_DRUNKENNESS {
				sa.RemoveParticipant(participant)
			}
		}
	}
}

// MonitorZone monitors the assigned zone and performs patrols and participant checks.
func (sa *SecurityAgent) MonitorZone() {
	if time.Since(sa.LastPatrol) >= sa.PatrolInterval {
		sa.Patrol()
		sa.LastPatrol = time.Now()
	}

	for _, participant := range sa.AssignedZone.Participants {
		if participant.State.DrunkennessLevel > CRITICAL_DRUNKENNESS {
			sa.RemoveParticipant(participant)
		}
	}
}

// RemoveParticipant removes a participant from the assigned zone.
func (sa *SecurityAgent) RemoveParticipant(p *Participant) {
	sa.AssignedZone.RemoveParticipant(p)
	p.Leave()
}

// CheckEntrance checks if a participant is allowed to enter the zone.
// Returns true if the participant is allowed to enter, false otherwise.
func (sa *SecurityAgent) CheckEntrance(p *Participant) bool {
	return len(p.BroughtDrinks) == 0
}

// String returns a string representation of the security agent.
// Returns a string describing the security agent's details.
func (sa SecurityAgent) String() string {
	return fmt.Sprintf("SecurityAgent{Agent: %v, AssignedZone: %v}", sa.Agent, sa.AssignedZone)
}
