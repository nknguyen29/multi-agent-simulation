package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"simulation-soiree/source/pkg/types"
	"sync"
)

func (s *Simulation) Update() error {
	s.UI.Update()
	
	ebiten.SetTPS(s.TPS)

	var wg sync.WaitGroup
	for _, agent := range s.Board.AgentManager.Agents {
		wg.Add(1)
		go func(a *types.Agent) {
			defer wg.Done()
			//a.UpdateAgent()
		}(agent)
	}
	wg.Wait()
	return nil
}
