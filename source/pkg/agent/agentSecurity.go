package agent

import (
	"fmt"
	"simulation-soiree/source/pkg/position"
	"time"
)

// SecurityAgent represents a security agent with patrol capabilities
type SecurityAgent struct {
	Agent
	AssignedZone      *Zone         // AssignedZone is the zone assigned to the security agent
	LastPatrol        time.Time     // LastPatrol is the time when the last patrol was conducted
	PatrolInterval    time.Duration // PatrolInterval is the duration between patrols
	PatrolPoints      []PatrolPoint // PatrolPoints are the points the agent will patrol
	CurrentPointIndex int           // CurrentPointIndex is the index of the current patrol point
}

// SecurityPerception extends PerceptionData with security-specific information
type SecurityPerception struct {
	PerceptionData
	SuspiciousParticipants []*Participant    // Participants showing concerning behavior
	ZoneCrowding           map[*Zone]float64 // Crowding levels in visible zones
	SecurityThreats        []string          // Identified security concerns
}

// SecurityDecision extends DecisionOutput with security-specific decisions
type SecurityDecision struct {
	DecisionOutput
	EnforcementAction string       // Specific security action to take
	TargetParticipant *Participant // Participant to interact with
	PatrolTarget      PatrolPoint  // Next patrol point to visit
}

// Perceive implements security-specific perception
// Parameters:
//
//	env - the environment to perceive.
//
// Returns:
//
//	A SecurityPerception struct containing the perceived information.
func (sa *SecurityAgent) Perceive(env *Environment) SecurityPerception {
	basePerception := sa.Agent.Perceive(env)
	securityPerception := SecurityPerception{
		PerceptionData: basePerception,
		ZoneCrowding:   make(map[*Zone]float64),
	}

	// Identify suspicious participants
	for _, participant := range basePerception.NearbyParticipants {
		if sa.isSuspicious(participant) {
			securityPerception.SuspiciousParticipants = append(
				securityPerception.SuspiciousParticipants,
				participant,
			)
		}
	}

	// Assess zone crowding
	for _, zone := range basePerception.VisibleZones {
		crowdingLevel := float64(len(zone.Participants)) / float64(zone.MaxCapacity)
		securityPerception.ZoneCrowding[zone] = crowdingLevel

		if crowdingLevel > 0.9 {
			securityPerception.SecurityThreats = append(
				securityPerception.SecurityThreats,
				fmt.Sprintf("Overcrowding in %v", zone.Type),
			)
		}
	}

	return securityPerception
}

// Deliberate implements security-specific decision making
// Parameters:
//
//	perception - the current perception data.
//
// Returns:
//
//	A SecurityDecision struct containing the decision made.
func (sa *SecurityAgent) Deliberate(perception SecurityPerception) SecurityDecision {
	decision := SecurityDecision{
		DecisionOutput: DecisionOutput{
			Urgency: 0.5, // Default urgency
		},
	}

	// Handle immediate threats first
	if len(perception.SuspiciousParticipants) > 0 {
		mostCritical := sa.findMostCriticalParticipant(perception.SuspiciousParticipants)
		decision.SelectedAction = "enforce"
		decision.EnforcementAction = "remove_participant"
		decision.TargetParticipant = mostCritical
		decision.Urgency = 1.0
		return decision
	}

	// Check if it's time for patrol
	if time.Since(sa.LastPatrol) >= sa.PatrolInterval {
		decision.SelectedAction = "patrol"
		decision.PatrolTarget = sa.PatrolPoints[sa.CurrentPointIndex]
		decision.Urgency = 0.7
		return decision
	}

	// Default to monitoring current zone
	decision.SelectedAction = "monitor"
	decision.TargetZone = sa.AssignedZone
	return decision
}

// Act implements security-specific actions
// Parameters:
//
//	decision - the decision to execute.
func (sa *SecurityAgent) Act(decision SecurityDecision) {
	switch decision.SelectedAction {
	case "enforce":
		if decision.EnforcementAction == "remove_participant" &&
			decision.TargetParticipant != nil {
			sa.RemoveParticipant(decision.TargetParticipant)
		}

	case "patrol":
		sa.moveToPatrolPoint(decision.PatrolTarget)
		sa.LastPatrol = time.Now()
		sa.CurrentPointIndex = (sa.CurrentPointIndex + 1) % len(sa.PatrolPoints)

	case "monitor":
		sa.MonitorZone()
	}
}

// RunPDACycle executes the security-specific PDA cycle
func (sa *SecurityAgent) RunPDACycle() {
	perception := sa.Perceive(sa.Environment)
	decision := sa.Deliberate(perception)
	sa.Act(decision)
}

// Helper methods

// isSuspicious checks if a participant is behaving suspiciously
// Parameters:
//
//	p - the participant to check.
//
// Returns:
//
//	true if the participant is suspicious, false otherwise.
func (sa *SecurityAgent) isSuspicious(p *Participant) bool {
	return p.State.DrunkennessLevel > CRITICAL_DRUNKENNESS ||
		len(p.BroughtDrinks) > 0
}

// findMostCriticalParticipant finds the participant with the highest threat level
// Parameters:
//
//	suspects - the list of suspicious participants.
//
// Returns:
//
//	The participant with the highest threat level.
func (sa *SecurityAgent) findMostCriticalParticipant(suspects []*Participant) *Participant {
	var mostCritical *Participant
	highestThreat := 0.0

	for _, p := range suspects {
		threatLevel := p.State.DrunkennessLevel
		if threatLevel > highestThreat {
			highestThreat = threatLevel
			mostCritical = p
		}
	}

	return mostCritical
}

// moveToPatrolPoint moves the security agent to a patrol point
// Parameters:
//
//	point - the patrol point to move to.
func (sa *SecurityAgent) moveToPatrolPoint(point PatrolPoint) {
	sa.Move(point.Position)
	time.Sleep(point.WaitTime) // Simulate observation time at patrol point
}

// MonitorZone implements zone monitoring behavior
func (sa *SecurityAgent) MonitorZone() {
	if sa.AssignedZone == nil {
		return
	}

	for _, participant := range sa.AssignedZone.Participants {
		if participant.State.DrunkennessLevel > CRITICAL_DRUNKENNESS {
			sa.RemoveParticipant(participant)
		}
	}
}

// RemoveParticipant removes a participant from the zone
// Parameters:
//
//	p - the participant to remove.
func (sa *SecurityAgent) RemoveParticipant(p *Participant) {
	if sa.AssignedZone != nil {
		sa.AssignedZone.RemoveParticipant(p)
	}
	p.Leave()
}

// CheckEntrance verifies if a participant can enter
// Parameters:
//
//	p - the participant to check.
//
// Returns:
//
//	true if the participant can enter, false otherwise.
func (sa *SecurityAgent) CheckEntrance(p *Participant) bool {
	return len(p.BroughtDrinks) == 0
}

func (sa SecurityAgent) String() string {
	return fmt.Sprintf("SecurityAgent{Agent: %v, AssignedZone: %v}", sa.Agent, sa.AssignedZone)
}

// InitializePatrolPoints initializes the patrol points for the security agent.
func (sa *SecurityAgent) InitializePatrolPoints() {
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
