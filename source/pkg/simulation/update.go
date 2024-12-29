package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"math/rand"
	"simulation-soiree/source/pkg/types"
	"sync"
)

func (s *Simulation) Update() error {
	s.UI.Update()

	if s.Paused {
		return nil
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
			x := agent.Position.Position.X
			y := agent.Position.Position.Y

			if len(agent.CurrentPath) == 0 {
				rander := rand.Intn(4)
				switch rander {
				case 0:
					tmp := s.Board.Cases[x-1][y]
					if s.Board.IsValidCell(tmp) {
						agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					}
				case 1:
					tmp := s.Board.Cases[x][y-1]
					agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					if s.Board.IsValidCell(tmp) {
						agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					}
				case 2:
					tmp := s.Board.Cases[x+1][y]
					agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					if s.Board.IsValidCell(tmp) {
						agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					}
				case 3:
					tmp := s.Board.Cases[x][y+1]
					agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					if s.Board.IsValidCell(tmp) {
						agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					}
				}
				if len(agent.CurrentPath) != 0 {
					for i := 0; i < 10; i++ {
						curentX := agent.CurrentPath[len(agent.CurrentPath)-1].X
						curentY := agent.CurrentPath[len(agent.CurrentPath)-1].Y
						secondrander := rand.Intn(4)
						switch secondrander {
						case 0:
							tmp := s.Board.Cases[curentX-1][curentY]
							if s.Board.IsValidCell(tmp) {
								agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
							}
						case 1:
							tmp := s.Board.Cases[curentX][curentY-1]
							if s.Board.IsValidCell(tmp) {
								agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
							}
						case 2:
							tmp := s.Board.Cases[curentX+1][curentY]
							if s.Board.IsValidCell(tmp) {
								agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
							}
						case 3:
							tmp := s.Board.Cases[curentX][curentY+1]
							if s.Board.IsValidCell(tmp) {
								agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
							}
						}
					}
				}
				/*
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+1][y].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+2][y].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+3][y].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+3][y-1].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+3][y-2].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+3][y-3].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+2][y-3].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x+1][y-3].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x][y-3].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x][y-2].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x][y-1].Position)
					agent.CurrentPath = append(agent.CurrentPath, s.Board.Cases[x][y].Position)

				*/

			} else {
				newX := agent.CurrentPath[0].X
				newY := agent.CurrentPath[0].Y

				if newX-agent.Position.Position.X < 0 {
					agent.MovingDirection = 2
				} else if newX-agent.Position.Position.X > 0 {
					agent.MovingDirection = 3
				} else if newY-agent.Position.Position.Y > 0 {
					agent.MovingDirection = 0
				} else if newY-agent.Position.Position.Y < 0 {
					agent.MovingDirection = 1
				}

				agent.Position = s.Board.Cases[newX][newY]
				agent.FrameCount++

				if agent.FrameCount == 3 {
					agent.FrameCount = 0
				}

				if !s.Board.IsValidCell(agent.Position) {
					agent.Position = s.Board.Cases[x][y]
				}
				agent.CurrentPath = agent.CurrentPath[1:]
			}

			//a.UpdateAgent()
		}(agent)
	}
	wg.Wait()
	return nil
}
