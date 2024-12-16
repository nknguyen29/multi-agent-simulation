package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"simulation-soiree/source/pkg/types"
	"sync"
	"time"
)

func (s *Simulation) Update() error {
	ebiten.SetTPS(s.TPS)

	time.Sleep(300 * time.Millisecond)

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
