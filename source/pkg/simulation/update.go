package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"simulation-soiree/source/pkg/types"
	"sync"
)

func (s *Simulation) Update() error {
	s.UI.Update()

	if s.Paused {
		return nil
	}
	m := makeAgentList(s)
	if len(m) != s.SavedLen {
		s.Selector.SetEntries(m)
		s.SavedLen = len(m)
	}
	ebiten.SetTPS(s.TPS)

	for _, agent := range s.Board.AgentManager.Agents {
		if agent.Position != nil {
			s.Board.Cases[agent.Position.Position.X][agent.Position.Position.Y].Agents = append(s.Board.Cases[agent.Position.Position.X][agent.Position.Position.Y].Agents, agent)
		}
	}

	var wg sync.WaitGroup
	for _, agent := range s.Board.AgentManager.Agents {
		wg.Add(1)
		go func(a *types.Agent) {
			defer wg.Done()
			a.UpdateAgent()
		}(agent)
	}
	wg.Wait()
	return nil
}
