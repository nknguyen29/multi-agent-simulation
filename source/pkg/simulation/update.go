package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
)

func (s *Simulation) Update() error {
	// TODO UI update
	s.UI.Update()

	if s.Paused {
		return nil
	}

	ebiten.SetTPS(s.TPS)

	// Update all participants
	for _, p := range s.Environment.AllParticipants {
		if !p.HasLeft() {
			p.RunPDACycle()
		}
	}

	// Update security agents
	for _, sa := range s.Environment.SecurityAgents {
		sa.RunPDACycle()
	}

	// Update environment state
	s.Environment.UpdateState()

	// Update all zones
	for _, zone := range s.Environment.Zones {
		zone.UpdateState()
		zone.ProcessQueue()
	}

	return nil
}
