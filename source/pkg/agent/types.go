package agent

import (
	"simulation-soiree/source/pkg/position"
	"time"
)

// Constants for simulation boundaries and thresholds
const (
	MAX_DRUNKENNESS        = 100.0 // Maximum possible drunkenness level
	MAX_SATISFACTION       = 100.0 // Maximum possible satisfaction level
	CRITICAL_DRUNKENNESS   = 90.0  // Level at which security intervenes
	SATISFACTION_THRESHOLD = 0.0   // Minimum acceptable satisfaction
	MAX_TIME_UNSATISFIED   = 20.0  // Maximum time (seconds) participant tolerates being unsatisfied
	INTERACTION_DISTANCE   = 5.0   // Distance for social interactions
	MOVEMENT_SPEED         = 1     // Base movement speed
	PATROL_RADIUS          = 5     // Security patrol radius
	MAX_GROUP_DISTANCE     = 10.0  // Maximum distance between group members
	MAX_ALONE_TIME         = 300.0 // Maximum time (seconds) willing to be separated from group
)

// PersonalityType defines different participant personalities
type PersonalityType string

const (
	ECONOMICAL  PersonalityType = "ECONOMICAL"  // Prioritizes budget management
	PARTY_LOVER PersonalityType = "PARTY_LOVER" // Prioritizes drinking and dancing
	FOODIE      PersonalityType = "FOODIE"      // Prioritizes eating
	SOCIAL      PersonalityType = "SOCIAL"      // Prioritizes social interactions
)

// GroupActivity defines possible group activities
type GroupActivity string

const (
	TOGETHER_BAR   GroupActivity = "BAR"      // Group is at the bar
	TOGETHER_DANCE GroupActivity = "DANCE"    // Group is dancing
	TOGETHER_REST  GroupActivity = "REST"     // Group is resting
	SEPARATE       GroupActivity = "SEPARATE" // Group is temporarily separated
)

// GroupState tracks the current state of a friend group
type GroupState struct {
	CurrentActivity    GroupActivity            // What the group is currently doing
	LastActivityChange time.Time                // When the activity last changed
	Cohesion           float64                  // How well the group is staying together (0-1)
	MemberSatisfaction map[*Participant]float64 // Individual member satisfaction with group
}

// FriendGroup represents a group of friends that coordinate activities
type FriendGroup struct {
	Members      []*Participant    // List of participants in the group
	Leader       *Participant      // Group leader who influences decisions
	MeetingPoint position.Position // Agreed meeting location
	Activity     GroupActivity     // Current group activity
	State        GroupState        // Current state of the group
}

// ParticipantProfile defines static characteristics of a participant
type ParticipantProfile struct {
	Personality         PersonalityType // Basic personality type
	ToleranceThreshold  float64         // Minimum satisfaction before leaving
	SocialRadius        float64         // Preferred social interaction distance
	MetabolismRate      float64         // Rate at which needs increase
	InitialBudget       float64         // Starting budget
	PreferredActivities []string        // Activities this participant enjoys
	InteractionStyle    string          // How they prefer to interact with others
}

// ParticipantState tracks current state and needs of a participant
type ParticipantState struct {
	// Physical States
	DrunkennessLevel float64       // Current level of intoxication (0-100)
	TimeSinceToilet  time.Duration // Time since last toilet visit
	HasLeftFlag      bool          // Whether participant has left
	RemainingBudget  float64       // Current money available

	// Current Needs (higher = stronger need)
	ToiletNeed        float64 // Urgency of toilet need (0-100)
	ThirstLevel       float64 // Current thirst level (0-100)
	HungerLevel       float64 // Current hunger level (0-100)
	TirednessLevel    float64 // Current fatigue level (0-100)
	DanceUrge         float64 // Desire to dance (0-100)
	PersonalSpaceNeed float64 // Need for space (0-100)
	SocialNeed        float64 // Need for social interaction (0-100)

	// Behavioral States
	CurrentActivity    string       // What they're currently doing
	LastActivityChange time.Time    // When they last changed activities
	LastInteraction    time.Time    // Last social interaction time
	InteractionTarget  *Participant // Who they're interacting with
}

// SatisfactionGauges measures satisfaction levels with different aspects
type SatisfactionGauges struct {
	// Individual Satisfaction Measures (higher = more satisfied)
	PhysicalComfort    float64 // Comfort with physical state
	DrinkSatisfaction  float64 // Satisfaction with drinking
	FoodSatisfaction   float64 // Satisfaction with food
	MusicSatisfaction  float64 // Satisfaction with music/dancing
	SocialSatisfaction float64 // Satisfaction with social interaction
	BudgetSatisfaction float64 // Satisfaction with spending
	GroupSatisfaction  float64 // Satisfaction with group interaction

	// Overall Measures
	GlobalSatisfaction float64 // Overall satisfaction level
	TimeUnsatisfied    float64 // Time spent below threshold

	// Historical Data
	SatisfactionHistory []float64 // Track satisfaction over time
	LastUpdate          time.Time // When satisfaction was last updated
}

// PatrolPoint represents a security patrol checkpoint
type PatrolPoint struct {
	Position position.Position // Location to check
	WaitTime time.Duration     // Time to spend at this point
	Priority float64           // Importance of this checkpoint
	Purpose  string            // Why this point needs checking
}
