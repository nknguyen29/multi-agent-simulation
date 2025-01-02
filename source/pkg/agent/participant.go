package agent

import (
	"errors"
	"fmt"
	"math"
	"simulation-soiree/source/pkg/object"
	"time"
)

// Participant represents an individual at the party
type Participant struct {
	Agent
	Profile        ParticipantProfile  // Profile contains the participant's profile information.
	State          ParticipantState    // State represents the current state of the participant.
	Satisfaction   SatisfactionGauges  // Satisfaction holds various satisfaction metrics for the participant.
	Friends        []*Participant      // Friends is a list of the participant's friends.
	Group          *FriendGroup        // Group is the friend group the participant belongs to.
	TimeSinceAlone time.Time           // TimeSinceAlone tracks the time since the participant was last alone.
	BroughtDrinks  []object.Consumable // BroughtDrinks is a list of drinks brought by the participant.
	LastUpdate     time.Time           // LastUpdate is the last time the participant's state was updated.
}

// UpdateState updates the participant's state based on time elapsed
// Parameters:
//
//	dt - the duration since the last update.
func (p *Participant) UpdateState(dt time.Duration) {
	timeElapsed := time.Since(p.LastUpdate)
	metabolismFactor := p.Profile.MetabolismRate * float64(timeElapsed.Seconds())

	// Update physical needs
	p.State.ThirstLevel += metabolismFactor
	p.State.HungerLevel += metabolismFactor * 0.5
	p.State.ToiletNeed += metabolismFactor * (p.State.DrunkennessLevel / 100)
	p.State.TirednessLevel += metabolismFactor * 0.3
	p.State.SocialNeed += metabolismFactor * 0.2

	// Personal space need increases in crowded areas (implementation dependent on environment)
	p.updatePersonalSpaceNeed()

	// Natural decrease in drunkenness over time
	p.State.DrunkennessLevel = math.Max(0, p.State.DrunkennessLevel-float64(timeElapsed.Seconds())*0.5)

	// Update satisfaction metrics
	p.UpdateSatisfaction()
	p.UpdateTimeUnsatisfied(dt)
	p.UpdateGroupStatus()

	p.LastUpdate = time.Now()
}

// updatePersonalSpaceNeed updates need for personal space based on surroundings
func (p *Participant) updatePersonalSpaceNeed() {
	// This would be implemented based on the number of nearby participants
	// For now, just increase slightly over time
	p.State.PersonalSpaceNeed += 0.1
}

// UpdateSatisfaction calculates current satisfaction levels
func (p *Participant) UpdateSatisfaction() {
	// Physical comfort based on toilet need and personal space
	p.Satisfaction.PhysicalComfort = 100 - ((p.State.ToiletNeed + p.State.PersonalSpaceNeed) / 2)

	// Drink satisfaction based on thirst and ideal drunkenness
	idealDrunkLevel := p.getIdealDrunkennessLevel()
	drunkDeviation := math.Abs(p.State.DrunkennessLevel - idealDrunkLevel)
	p.Satisfaction.DrinkSatisfaction = 100 - p.State.ThirstLevel - (drunkDeviation / 2)

	// Food satisfaction
	p.Satisfaction.FoodSatisfaction = 100 - p.State.HungerLevel

	// Music satisfaction related to dance urge and tiredness
	p.Satisfaction.MusicSatisfaction = 100 - math.Abs(p.State.DanceUrge-50) - (p.State.TirednessLevel * 0.3)

	// Social satisfaction
	p.Satisfaction.SocialSatisfaction = 100 - p.State.SocialNeed

	// Budget satisfaction
	spendingRatio := p.State.RemainingBudget / p.Profile.InitialBudget
	p.Satisfaction.BudgetSatisfaction = spendingRatio * 100

	// Group satisfaction
	p.updateGroupSatisfaction()

	// Update global satisfaction
	p.Satisfaction.GlobalSatisfaction = p.CalculateGlobalSatisfaction()
}

// updateGroupSatisfaction updates satisfaction with friend group
func (p *Participant) updateGroupSatisfaction() {
	if p.Group == nil {
		p.Satisfaction.GroupSatisfaction = 100 // No group expectations
		return
	}

	nearbyFriends := 0
	for _, friend := range p.Group.Members {
		if friend != p && !friend.HasLeft() {
			distance := p.CalculateDistance(friend.Position)
			if distance <= MAX_GROUP_DISTANCE {
				nearbyFriends++
			}
		}
	}

	groupSize := len(p.Group.Members) - 1 // Excluding self
	if groupSize > 0 {
		p.Satisfaction.GroupSatisfaction = float64(nearbyFriends) / float64(groupSize) * 100
	} else {
		p.Satisfaction.GroupSatisfaction = 100
	}
}

// getIdealDrunkennessLevel returns target drunkenness based on personality
// Returns:
//
//	The ideal drunkenness level as a float64.
func (p *Participant) getIdealDrunkennessLevel() float64 {
	switch p.Profile.Personality {
	case PARTY_LOVER:
		return 60.0
	case SOCIAL:
		return 40.0
	case ECONOMICAL:
		return 20.0
	case FOODIE:
		return 30.0
	default:
		return 30.0
	}
}

// GetWeightsByPersonality returns importance weights for different satisfactions
// Returns:
//
//	A map of satisfaction categories to their respective weights.
func (p *Participant) GetWeightsByPersonality() map[string]float64 {
	switch p.Profile.Personality {
	case ECONOMICAL:
		return map[string]float64{
			"physical": 0.2, "drink": 0.1, "food": 0.1,
			"music": 0.1, "social": 0.1, "budget": 0.3, "group": 0.1,
		}
	case PARTY_LOVER:
		return map[string]float64{
			"physical": 0.1, "drink": 0.3, "food": 0.1,
			"music": 0.2, "social": 0.1, "budget": 0.1, "group": 0.1,
		}
	case FOODIE:
		return map[string]float64{
			"physical": 0.15, "drink": 0.1, "food": 0.3,
			"music": 0.1, "social": 0.1, "budget": 0.15, "group": 0.1,
		}
	case SOCIAL:
		return map[string]float64{
			"physical": 0.1, "drink": 0.15, "food": 0.1,
			"music": 0.1, "social": 0.3, "budget": 0.1, "group": 0.15,
		}
	default:
		return map[string]float64{
			"physical": 0.15, "drink": 0.15, "food": 0.15,
			"music": 0.15, "social": 0.15, "budget": 0.15, "group": 0.1,
		}
	}
}

// UpdateTimeUnsatisfied tracks time spent unsatisfied
// Parameters:
//
//	dt - the duration since the last update.
func (p *Participant) UpdateTimeUnsatisfied(dt time.Duration) {
	if p.Satisfaction.GlobalSatisfaction < SATISFACTION_THRESHOLD {
		p.Satisfaction.TimeUnsatisfied += dt.Seconds()
	} else {
		p.Satisfaction.TimeUnsatisfied = math.Max(0, p.Satisfaction.TimeUnsatisfied-dt.Seconds()*0.5)
	}
}

// CalculateGlobalSatisfaction computes overall satisfaction level
// Returns:
//
//	The global satisfaction level as a float64.
func (p *Participant) CalculateGlobalSatisfaction() float64 {
	weights := p.GetWeightsByPersonality()

	satisfaction := (p.Satisfaction.PhysicalComfort*weights["physical"] +
		p.Satisfaction.DrinkSatisfaction*weights["drink"] +
		p.Satisfaction.FoodSatisfaction*weights["food"] +
		p.Satisfaction.MusicSatisfaction*weights["music"] +
		p.Satisfaction.SocialSatisfaction*weights["social"] +
		p.Satisfaction.BudgetSatisfaction*weights["budget"] +
		p.Satisfaction.GroupSatisfaction*weights["group"])

	// Apply social pressure from friends
	if len(p.Friends) > 0 {
		unsatisfiedFriends := 0
		for _, friend := range p.Friends {
			if friend.Satisfaction.GlobalSatisfaction < SATISFACTION_THRESHOLD {
				unsatisfiedFriends++
			}
		}
		socialFactor := 1.0 - (float64(unsatisfiedFriends) / float64(len(p.Friends)) * 0.3)
		satisfaction *= socialFactor
	}

	return math.Min(100, math.Max(0, satisfaction))
}

// Consume handles consumption of food or drinks
// Parameters:
//
//	c - the consumable object to be consumed.
//
// Returns:
//
//	An error if the participant has insufficient budget, otherwise nil.
func (p *Participant) Consume(c object.Consumable) error {
	if p.State.RemainingBudget < c.Price {
		return errors.New("insufficient budget")
	}

	p.State.RemainingBudget -= c.Price
	p.State.DrunkennessLevel = math.Min(MAX_DRUNKENNESS, p.State.DrunkennessLevel+c.DrunkennessEffect)
	p.State.HungerLevel = math.Max(0, p.State.HungerLevel-c.SatietyEffect)
	p.State.ToiletNeed += c.DrunkennessEffect * 0.5
	p.State.ThirstLevel = math.Max(0, p.State.ThirstLevel-30) // Reduce thirst

	return nil
}

// UseToilet resets toilet-related states
func (p *Participant) UseToilet() {
	p.State.ToiletNeed = 0
	p.State.TimeSinceToilet = 0
}

// ShouldLeave determines if participant should leave the party
// Returns:
//
//	True if the participant should leave, false otherwise.
func (p *Participant) ShouldLeave() bool {
	if p.State.HasLeftFlag {
		return true
	}

	// Check if friends have left
	for _, friend := range p.Friends {
		if friend.State.HasLeftFlag {
			return true
		}
	}

	// Check satisfaction thresholds
	if p.Satisfaction.TimeUnsatisfied > MAX_TIME_UNSATISFIED {
		return true
	}

	if p.State.DrunkennessLevel > CRITICAL_DRUNKENNESS {
		return true
	}

	return p.Satisfaction.GlobalSatisfaction < p.Profile.ToleranceThreshold
}

// Leave marks participant as having left
func (p *Participant) Leave() {
	p.State.HasLeftFlag = true
}

// HasLeft checks if participant has left
// Returns:
//
//	True if the participant has left, false otherwise.
func (p *Participant) HasLeft() bool {
	return p.State.HasLeftFlag
}

// UpdateGroupStatus updates group-related states
func (p *Participant) UpdateGroupStatus() {
	if p.Group == nil {
		return
	}

	alone := true
	for _, friend := range p.Group.Members {
		if friend != p && !friend.HasLeft() {
			distance := p.CalculateDistance(friend.Position)
			if distance <= MAX_GROUP_DISTANCE {
				alone = false
				break
			}
		}
	}

	if alone {
		if p.TimeSinceAlone.IsZero() {
			p.TimeSinceAlone = time.Now()
		}
		if time.Since(p.TimeSinceAlone) > MAX_ALONE_TIME {
			p.State.SocialNeed += 5.0
		}
	} else {
		p.TimeSinceAlone = time.Time{}
		p.State.SocialNeed = math.Max(0, p.State.SocialNeed-2.0)
	}
}

// FollowGroupActivity adjusts behavior based on group activity
func (p *Participant) FollowGroupActivity() {
	if p.Group == nil || p.Group.Leader == nil || p == p.Group.Leader {
		return
	}

	switch p.Group.Activity {
	case TOGETHER_BAR:
		p.State.ThirstLevel += 5 // Increase desire to drink when group is at bar
	case TOGETHER_DANCE:
		p.State.DanceUrge += 5 // Increase desire to dance with group
	case TOGETHER_REST:
		p.State.TirednessLevel = math.Max(0, p.State.TirednessLevel-2) // Recover energy while resting
	}
}

// String returns a string representation of the participant
// Returns:
//
//	A string describing the participant's position, personality, global satisfaction, drunkenness level, and budget.
func (p Participant) String() string {
	return fmt.Sprintf("Participant{Position: %v, Personality: %v, GlobalSatisfaction: %.2f, DrunkennessLevel: %.2f, Budget: %.2f}",
		p.Position, p.Profile.Personality, p.Satisfaction.GlobalSatisfaction, p.State.DrunkennessLevel, p.State.RemainingBudget)
}
