// simulation/update.go
package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"math/rand"
	"simulation-soiree/source/pkg/agent"
)

func (s *Simulation) Update() error {
	s.UI.Update()

	if s.Paused {
		return nil
	}

	ebiten.SetTPS(s.TPS)

	// Run the simulation cycle
	for _, participant := range s.Environment.AllParticipants {
		if !participant.HasLeft() {
			// Increase needs based on personality
			switch participant.Profile.Personality {
			case agent.PARTY_LOVER:
				participant.State.DanceUrge += 5
				participant.State.SocialNeed += 3
			case agent.SOCIAL:
				participant.State.SocialNeed += 4
				if len(participant.Friends) > 0 && rand.Float64() < 0.2 {
					participant.State.SocialNeed = 90
				}
			case agent.FOODIE:
				participant.State.HungerLevel += 3
				if rand.Float64() < 0.1 {
					participant.State.ThirstLevel += 10
				}
			}

			// Group dynamics
			if participant.Group != nil {
				for _, friend := range participant.Group.Members {
					if !friend.HasLeft() && friend != participant {
						if friend.State.DanceUrge > 80 {
							participant.State.DanceUrge += 10
						}
						if friend.State.DrunkennessLevel > participant.State.DrunkennessLevel+20 {
							participant.State.ThirstLevel += 15
						}
					}
				}
			}

			participant.RunPDACycle()

			// Post-action effects
			if participant.State.CurrentActivity == "dance" {
				participant.State.TirednessLevel += 5
				participant.State.ThirstLevel += 3
			}
			if participant.State.DrunkennessLevel > 60 {
				participant.State.ToiletNeed += 5
			}
		}
	}

	// Update security agents
	for _, security := range s.Environment.SecurityAgents {
		security.RunPDACycle()
	}

	// Update environment and zones
	s.Environment.UpdateState()
	for _, zone := range s.Environment.Zones {
		zone.UpdateState()
		zone.ProcessQueue()
	}

	return nil
}
