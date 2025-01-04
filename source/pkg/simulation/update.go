package simulation

import (
	"math/rand"
	"simulation-soiree/source/pkg/types"
	"sync"

	//"simulation-soiree/source/pkg/position"

	"github.com/hajimehoshi/ebiten/v2"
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

			/*if agent.Etat.EnvieToilette > 50 {
							if len(agent.CurrentPath) == 0 {
			                    destination := s.findSpecificCase(5)
			                    if destination != nil {
			                        agent.CurrentPath = s.findPath(agent.Position.Position, *destination)
			                    }
			                }

						}*/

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
					if x+1 > 49 {
						tmp = s.Board.Cases[x-1][y]
					}
					agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					if s.Board.IsValidCell(tmp) {
						agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
					}
				case 3:
					tmp := s.Board.Cases[x][y+1]
					if y+1 > 49 {
						tmp = s.Board.Cases[x][y-1]
					}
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
							if x+1 > 40 {
								tmp = s.Board.Cases[curentX-1][curentY]
							}
							if s.Board.IsValidCell(tmp) {
								agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
							}
						case 3:
							tmp := s.Board.Cases[curentX][curentY+1]
							if y+1 > 40 {
								tmp = s.Board.Cases[curentX][curentY-1]
							}
							if s.Board.IsValidCell(tmp) {
								agent.CurrentPath = append(agent.CurrentPath, tmp.Position)
							}
						}
					}
				}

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

/*
func (s *Simulation) findSpecificCase(value *types.Cell) *position.Position {
    for x := range s.Board.Cases {
        for y := range s.Board.Cases[x] {
			if s.Board.Cases[x][y] == value {
                return &position.Position{X: x, Y: y}
            }
        }
    }
    return nil
}*/

/*func (s *Simulation) determinerDestination(p *types.Agent) position.Position {
    // Définir les positions cibles
    toiletPosition := position.Position{X: 600, Y: 100}
    dancePosition := position.Position{X: 600 / 2, Y: 600}
    foodPosition := position.Position{X: 500, Y: 500}

    // Coefficients pour les envies
    coeffToilette := p.Etat.EnvieToilette
    coeffDanser := p.Etat.EnvieDanser
    coeffManger := p.Etat.EnvieNourriture

    // Déterminer la destination avec le score le plus élevé
    if coeffToilette > coeffDanser && coeffToilette > coeffManger {
        return toiletPosition
    } else if coeffDanser > coeffToilette && coeffDanser > coeffManger {
        return dancePosition
    } else {
        return foodPosition
    }
}
*/
