package agent

import (
	"fmt"
	"math"
	"simulation-soiree/source/pkg/position"
	"time"
)

// Security Agent
type SecurityAgent struct {
	Agent
	AssignedZone      *Zone
	LastPatrol        time.Time
	PatrolInterval    time.Duration
	PatrolPoints      []PatrolPoint
	CurrentPointIndex int
}

// Methods for SecurityAgent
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

func (sa *SecurityAgent) RemoveParticipant(p *Participant) {
	sa.AssignedZone.RemoveParticipant(p)
	p.Leave()
}

func (sa *SecurityAgent) CheckEntrance(p *Participant) bool {
	return len(p.BroughtDrinks) == 0
}

func (sa SecurityAgent) String() string {
	return fmt.Sprintf("SecurityAgent{Agent: %v, AssignedZone: %v}", sa.Agent, sa.AssignedZone)
}
