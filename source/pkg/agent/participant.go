package agent

import (
	"errors"
	"fmt"
	"math"
	"simulation-soiree/source/pkg/environment"
	"simulation-soiree/source/pkg/object"
	"simulation-soiree/source/pkg/position"
	"time"
)

// Participant represents an individual at the party
type Participant struct {
	Agent                              // Embeds the base Agent struct
	Profile        ParticipantProfile  // Static characteristics and preferences
	State          ParticipantState    // Current dynamic state
	Satisfaction   SatisfactionGauges  // Various satisfaction metrics
	Friends        []*Participant      // List of friends
	Group          *FriendGroup        // Friend group they belong to
	TimeSinceAlone time.Time           // Tracks time since last group interaction
	BroughtDrinks  []object.Consumable // Drinks brought to the party
	LastUpdate     time.Time           // Last state update timestamp
}

// ParticipantPerception extends PerceptionData with participant-specific information
type ParticipantPerception struct {
	PerceptionData
	VisibleFriends     []*Participant         // Friends within vision range
	AvailableStands    map[*object.Stand]bool // Accessible stands
	ZoneAtmosphere     map[*Zone]float64      // Perceived atmosphere of each zone
	GroupActivity      GroupActivity          // Current group activity
	TimeSinceLastDrink time.Duration          // Time since last consumed drink
}

// ParticipantDecision extends DecisionOutput with participant-specific decisions
type ParticipantDecision struct {
	DecisionOutput
	ConsumableChoice *object.Consumable // Selected item to consume
	SocialAction     string             // Type of social interaction
	TargetFriend     *Participant       // Friend to interact with
	DanceIntensity   float64            // How energetically to dance
}

// Perceive implements participant-specific perception
func (p *Participant) Perceive(env *Environment) ParticipantPerception {
	basePerception := p.Agent.Perceive(env)
	participantPerception := ParticipantPerception{
		PerceptionData:  basePerception,
		AvailableStands: make(map[*object.Stand]bool),
		ZoneAtmosphere:  make(map[*Zone]float64),
	}

	// Identify visible friends
	for _, other := range basePerception.NearbyParticipants {
		if p.isFriend(other) {
			participantPerception.VisibleFriends = append(
				participantPerception.VisibleFriends,
				other,
			)
		}
	}

	// Assess available stands and zone atmosphere
	for _, stand := range basePerception.NearbyStands {
		distance := p.CalculateDistance(stand.Position)
		participantPerception.AvailableStands[stand] = distance <= INTERACTION_DISTANCE
	}

	for _, zone := range basePerception.VisibleZones {
		atmosphere := p.evaluateZoneAtmosphere(zone, basePerception.NoiseLevel)
		participantPerception.ZoneAtmosphere[zone] = atmosphere
	}

	// Get current group activity if in a group
	if p.Group != nil {
		participantPerception.GroupActivity = p.Group.Activity
	}

	return participantPerception
}

// Deliberate implements participant-specific decision making
func (p *Participant) Deliberate(perception ParticipantPerception) ParticipantDecision {
	decision := ParticipantDecision{
		DecisionOutput: DecisionOutput{
			Urgency: 0.5, // Default urgency
		},
	}

	// Update internal state based on perception
	p.UpdateState(time.Since(p.LastUpdate))

	// Check if should leave party
	if p.ShouldLeave() {
		decision.SelectedAction = "leave"
		decision.Urgency = 1.0
		decision.TargetZone = p.findNearestZoneByType(perception.VisibleZones, environment.ENTREE)
		return decision
	}

	// Priority order: Toilet > Drinks > Dance > Social
	switch {
	case p.State.ToiletNeed > 80:
		decision.SelectedAction = "seek_toilet"
		decision.Urgency = p.State.ToiletNeed / 100.0
		decision.TargetZone = p.findNearestZoneByType(perception.VisibleZones, environment.TOILETTES)

	case p.State.ThirstLevel > 60:
		decision.SelectedAction = "get_drink"
		decision.Urgency = p.State.ThirstLevel / 100.0
		decision.ConsumableChoice = p.selectBestConsumable(perception.AvailableStands)

	case p.State.DanceUrge > 70:
		decision.SelectedAction = "dance"
		decision.DanceIntensity = p.calculateDanceIntensity()
		decision.TargetZone = p.findNearestZoneByType(perception.VisibleZones, environment.ESPACE_DANSE)

	case p.State.SocialNeed > 50 && len(perception.VisibleFriends) > 0:
		decision.SelectedAction = "socialize"
		decision.TargetFriend = p.selectSocialTarget(perception.VisibleFriends)
	}

	// Override with group activity if needed
	if p.shouldFollowGroup(perception.GroupActivity) {
		decision = p.adjustForGroupActivity(decision, perception.GroupActivity)
	}

	return decision
}

// Move implements participant-specific movement
func (p *Participant) Move(newPosition position.Position) {
	// Handle zone transition
	oldZone := p.Environment.GetZoneAt(p.Position)
	newZone := p.Environment.GetZoneAt(newPosition)

	if newZone != oldZone {
		fmt.Printf(" <!> Participant %v moving to %v (old zone: %v, new zone: %v) <!>\n",
			p.ID, newPosition, oldZone, newZone)
		if oldZone != nil {
			oldZone.RemoveParticipant(p)
		}
		if newZone != nil {
			newZone.AddParticipant(p)
		}
	}

	p.Agent.Move(newPosition)
}

// Act implements participant-specific actions
func (p *Participant) Act(decision ParticipantDecision) {
	switch decision.SelectedAction {
	case "leave":
		if decision.TargetZone != nil {
			p.Move(decision.TargetZone.Position)
		}
		p.Leave()

	case "seek_toilet":
		if decision.TargetZone != nil {
			p.Move(decision.TargetZone.Position)
			p.UseToilet()
		}

	case "get_drink":
		if decision.ConsumableChoice != nil {
			err := p.Consume(*decision.ConsumableChoice)
			if err != nil {
				// Handle consumption error
				p.Satisfaction.BudgetSatisfaction -= 10
			}
		}

	case "dance":
		if decision.TargetZone != nil {
			p.Move(decision.TargetZone.Position)
			p.State.TirednessLevel += decision.DanceIntensity * 0.1
			p.State.DanceUrge = math.Max(0, p.State.DanceUrge-20)
			p.Satisfaction.MusicSatisfaction += 10
		}

	case "socialize":
		if decision.TargetFriend != nil {
			p.Move(decision.TargetFriend.Position)
			p.State.SocialNeed = math.Max(0, p.State.SocialNeed-15)
			p.Satisfaction.SocialSatisfaction += 5
		}
	// default case : print a warning
	default:
		//log.Printf("No choice: %s", decision.SelectedAction)
	}

	p.LastUpdate = time.Now()
}

// RunPDACycle executes one complete Perception-Deliberation-Action cycle
func (p *Participant) RunPDACycle() {
	perception := p.Perceive(p.Environment)
	decision := p.Deliberate(perception)
	p.Act(decision)
}

// Helper methods

func (p *Participant) isFriend(other *Participant) bool {
	for _, friend := range p.Friends {
		if friend == other {
			return true
		}
	}
	return false
}

func (p *Participant) evaluateZoneAtmosphere(zone *Zone, noiseLevel float64) float64 {
	atmosphere := 50.0 // Base atmosphere

	// Adjust based on zone type and participant personality
	switch zone.Type {
	case environment.ESPACE_DANSE:
		if p.Profile.Personality == PARTY_LOVER {
			atmosphere += 30
		}
	case environment.BAR:
		if p.Profile.Personality == SOCIAL {
			atmosphere += 20
		}
	}

	// Add noise impact based on personality
	switch p.Profile.Personality {
	case PARTY_LOVER:
		// Party lovers don't mind noise as much
		atmosphere -= noiseLevel * 10
	case SOCIAL:
		// Social people prefer moderate noise levels
		if noiseLevel > 0.6 {
			atmosphere -= (noiseLevel - 0.6) * 30
		}
	default:
		// Others prefer quieter areas
		atmosphere -= noiseLevel * 20
	}

	return math.Min(100, math.Max(0, atmosphere))

	// Adjust for crowding
	crowdingFactor := float64(len(zone.Participants)) / float64(zone.MaxCapacity)
	atmosphere -= (crowdingFactor - 0.5) * 20 // Penalty for overcrowding

	return math.Min(100, math.Max(0, atmosphere))
}

func (p *Participant) findNearestZoneByType(zones []*Zone, zoneType environment.TypeZone) *Zone {
	var nearest *Zone
	minDistance := math.MaxFloat64

	for _, zone := range zones {
		if zone.Type == zoneType {
			distance := p.CalculateDistance(zone.Position)
			if distance < minDistance {
				minDistance = distance
				nearest = zone
			}
		}
	}

	return nearest
}

func (p *Participant) selectBestConsumable(stands map[*object.Stand]bool) *object.Consumable {
	var bestChoice *object.Consumable
	bestScore := -1.0

	for stand, isAccessible := range stands {
		if !isAccessible {
			continue
		}

		// Score each consumable based on needs and preferences
		for _, consumable := range stand.Consumables {
			score := p.scoreConsumable(consumable)
			if score > bestScore && p.State.RemainingBudget >= consumable.Price {
				bestScore = score
				bestChoice = consumable
			}
		}
	}

	return bestChoice
}

func (p *Participant) scoreConsumable(c *object.Consumable) float64 {
	score := 0.0

	// Consider budget
	budgetImpact := c.Price / p.State.RemainingBudget
	score -= budgetImpact * 20

	// Consider thirst
	if p.State.ThirstLevel > 50 {
		score += 30
	}

	// Consider personality
	switch p.Profile.Personality {
	case PARTY_LOVER:
		score += c.DrunkennessEffect
	case ECONOMICAL:
		score -= c.Price * 2
	case FOODIE:
		score += c.SatietyEffect * 2
	}

	return score
}

func (p *Participant) calculateDanceIntensity() float64 {
	// Base intensity on personality and current state
	intensity := 0.5 // Default intensity

	switch p.Profile.Personality {
	case PARTY_LOVER:
		intensity = 0.8
	case SOCIAL:
		intensity = 0.6
	}

	// Adjust for tiredness
	intensity *= (100 - p.State.TirednessLevel) / 100

	// Adjust for drunkenness
	intensity *= 1 + (p.State.DrunkennessLevel / 200) // Slight boost when drunk

	return math.Min(1.0, intensity)
}

func (p *Participant) shouldFollowGroup(groupActivity GroupActivity) bool {
	if p.Group == nil || p.Group.Leader == p {
		return false
	}

	// More likely to follow group when social need is high
	return p.State.SocialNeed > 40 || p.Satisfaction.GroupSatisfaction < 60
}

func (p *Participant) adjustForGroupActivity(decision ParticipantDecision, groupActivity GroupActivity) ParticipantDecision {
	switch groupActivity {
	case TOGETHER_BAR:
		if decision.Urgency < 0.8 { // Unless very urgent need
			decision.SelectedAction = "get_drink"
			decision.Urgency = 0.7
		}
	case TOGETHER_DANCE:
		if decision.Urgency < 0.8 {
			decision.SelectedAction = "dance"
			decision.DanceIntensity = p.calculateDanceIntensity() * 0.8 // Slightly reduced for group
			decision.Urgency = 0.7
		}
	}
	return decision
}

// UpdateState updates the participant's state based on time elapsed
func (p *Participant) UpdateState(dt time.Duration) {
	timeElapsed := time.Since(p.LastUpdate)
	metabolismFactor := p.Profile.MetabolismRate * float64(timeElapsed.Seconds())

	// Update physical needs
	p.State.ThirstLevel += metabolismFactor
	p.State.HungerLevel += metabolismFactor * 0.5
	p.State.ToiletNeed += metabolismFactor * (p.State.DrunkennessLevel / 100)
	p.State.TirednessLevel += metabolismFactor * 0.3
	p.State.SocialNeed += metabolismFactor * 0.2
	p.State.PersonalSpaceNeed += 0.1

	// Natural decrease in drunkenness over time
	p.State.DrunkennessLevel = math.Max(0, p.State.DrunkennessLevel-float64(timeElapsed.Seconds())*0.5)

	// Update satisfaction metrics
	p.UpdateSatisfaction()
	p.UpdateTimeUnsatisfied(dt)
	p.UpdateGroupStatus()
}

// UpdateSatisfaction calculates current satisfaction levels
func (p *Participant) UpdateSatisfaction() {
	perception := p.Perceive(p.Environment)

	// Add noise impact on physical comfort
	noiseImpact := perception.NoiseLevel * 20 // Scale noise impact
	p.Satisfaction.PhysicalComfort = math.Max(0,
		p.Satisfaction.PhysicalComfort-noiseImpact)

	// Impact music satisfaction in loud areas
	if perception.NoiseLevel > 0.7 {
		p.Satisfaction.MusicSatisfaction *= 0.8 // Reduce music enjoyment in very noisy areas
	}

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

	// Update group satisfaction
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
func (p *Participant) Consume(c object.Consumable) error {
	if p.State.RemainingBudget < c.Price {
		return errors.New("insufficient budget")
	}

	p.State.RemainingBudget -= c.Price
	p.State.DrunkennessLevel = math.Min(MAX_DRUNKENNESS, p.State.DrunkennessLevel+c.DrunkennessEffect)
	p.State.HungerLevel = math.Max(0, p.State.HungerLevel-c.SatietyEffect)
	p.State.ToiletNeed += c.DrunkennessEffect * 0.5
	p.State.ThirstLevel = math.Max(0, p.State.ThirstLevel-30)

	return nil
}

// UseToilet resets toilet-related states
func (p *Participant) UseToilet() {
	p.State.ToiletNeed = 0
	p.State.TimeSinceToilet = 0
}

// ShouldLeave determines if participant should leave the party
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

// String returns a string representation of the participant
func (p Participant) String() string {
	return fmt.Sprintf("Participant{Position: %v, Personality: %v, GlobalSatisfaction: %.2f, DrunkennessLevel: %.2f, Budget: %.2f}",
		p.Position, p.Profile.Personality, p.Satisfaction.GlobalSatisfaction, p.State.DrunkennessLevel, p.State.RemainingBudget)
}

func (p *Participant) selectSocialTarget(friends []*Participant) *Participant {
	perception := p.Perceive(p.Environment)

	// Harder to socialize in noisy areas
	if perception.NoiseLevel > 0.8 {
		// Reduce social interaction range
		p.Profile.SocialRadius *= 0.7
	}

	// Select friend with lowest satisfaction
	var target *Participant
	lowestSatisfaction := 100.0

	for _, friend := range friends {
		if friend.Satisfaction.GlobalSatisfaction < lowestSatisfaction {
			lowestSatisfaction = friend.Satisfaction.GlobalSatisfaction
			target = friend
		}
	}

	return target
}
