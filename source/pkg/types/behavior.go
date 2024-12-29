package types

import "fmt"

type HumanActions interface {
	Deliberate()
	Act()
	GetNeighboursWithinAcuity() []*Cell
}

type StudentBehavior struct {
	ST *Agent
}

type SecurityBehavior struct {
	SE *Agent
}

func (stb *StudentBehavior) GetNeighboursWithinAcuity() []*Cell {
	fmt.Println("Neighbours2")
	neighbours := stb.ST.Board.GetNeighbours(*stb.ST.Position)
	visited := make(map[*Cell]bool)
	for i := 1; i < stb.ST.Stats.Acuity; i++ {
		for _, neighbour := range neighbours {
			if neighbour == nil {
				continue
			}
			if _, ok := visited[neighbour]; !ok {
				visited[neighbour] = true
				neighbours = append(neighbours, stb.ST.Board.GetNeighbours(*neighbour)...)
			}
		}
	}

	return neighbours
}

func (stb *StudentBehavior) Deliberate() {
	stb.ST.Action = NOOP

	/** Stacked actions **/
	if len(stb.ST.StackAction) > 0 {
		stb.ST.Action = stb.ST.StackAction[0]
		stb.ST.StackAction = stb.ST.StackAction[1:]
		return
	}

	/** General actions **/
	if stb.ST.Body.Thirstiness > 80 || stb.ST.Body.Hungriness > 80 {
		if !stb.ST.MovingToTarget {
			stb.ST.Action = MOVE
			return
		}
	}

	if !stb.ST.MovingToTarget {
		stb.ST.Action = MOVE
		return
	}

}

/*
func (hb *StudentBehavior) Act() {
	switch hb.ST.Action {
	case MOVE:
		if !hb.ST.MovingToTarget {
			var targetHexagon *Cell
			targetHexagon = hb.ST.Target

			if targetHexagon == nil {
				memorizedHexes := make([]*Cell, 0)
				for _, v := range hb.ST.MapVision {
					for _, v2 := range v {
						if v2.Position.X != -1 && v2.Position.Y != -1 {
							hex := v2
							memorizedHexes = append(memorizedHexes, &hex)
						}
					}
				}
				targetHexagon = hb.ST.BestMove(memorizedHexes)
			}

			res := AStar(*hb.ST, *targetHexagon)
			hb.ST.CurrentPath = createPath(res, targetHexagon)
			if len(hb.ST.CurrentPath) < 2 {
				hb.ST.CurrentPath = nil
				break
			}
			hb.ST.CurrentPath = hb.ST.CurrentPath[:len(hb.ST.CurrentPath)-2]
			hb.ST.Target = targetHexagon
			hb.ST.MovingToTarget = true
		}

		if hb.ST.MovingToTarget && len(hb.ST.CurrentPath) > 0 {
			nextHexagon := hb.ST.CurrentPath[len(hb.ST.CurrentPath)-1]
			hb.ST.MoveToHexagon(hb.ST.Board.Cases[nextHexagon.X][nextHexagon.Y])
			hb.ST.CurrentPath = hb.ST.CurrentPath[:len(hb.ST.CurrentPath)-1]
		}

		/** Next move stacking **/
/*
		if hb.ST.MovingToTarget && len(hb.ST.CurrentPath) > 0 {
			hb.ST.StackAction = append(hb.ST.StackAction, MOVE)
		}

		if hb.ST.Position.Position == hb.ST.Target.Position {
			if hb.ST.Target.Type != NONE {
				hb.ST.StackAction = append(hb.ST.StackAction, GET)
			}
			hb.ST.Target = nil
			hb.ST.MovingToTarget = false
		}
	case GET:
		if hb.ST.Position.Type != NONE {
			hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "get", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
			hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
			hb.ST.ComIn = <-hb.ST.ComOut.commOut
			if hb.ST.ComIn.Valid {
				hb.ST.UpdateState(hb.ST.ComIn.Resource)
			}
		}
	case BUILD:
		hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "build", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
		hb.ST.Hut = &Hut{Position: hb.ST.Position, Inventory: make([]ResourceType, 0), Owner: hb.ST}
		hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
		hb.ST.ComIn = <-hb.ST.ComOut.commOut
		if hb.ST.ComIn.Valid {
			hb.ST.Inventory.Object[WOOD] -= Needs["hut"][WOOD]
			hb.ST.Inventory.Object[ROCK] -= Needs["hut"][ROCK]
			hb.ST.Inventory.Weight -= WeightWood * float64(Needs["hut"][WOOD])
			hb.ST.Inventory.Weight -= WeightRock * float64(Needs["hut"][ROCK])
		} else {
			hb.ST.Hut = nil
			hb.ST.StackAction = append(hb.ST.StackAction, MOVE)
		}
	case SLEEP:
		if hb.ST.Body.Tiredness >= 1 {
			hb.ST.Body.Tiredness -= 3
			hb.ST.StackAction = append(hb.ST.StackAction, SLEEP)
		}

	case STOREATHOME:
		hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "store-at-home", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
		hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
		hb.ST.ComIn = <-hb.ST.ComOut.commOut
		if hb.ST.ComIn.Valid {
			hb.ST.Inventory.Weight = 0
		}
	case EATFROMHOME:
		hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "eat-from-home", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
		hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
		hb.ST.ComIn = <-hb.ST.ComOut.commOut
		if hb.ST.ComIn.Valid {
			if hb.ST.ComIn.Resource == ANIMAL {
				hb.ST.Body.Hungriness -= 10 * AnimalFoodValueMultiplier
			} else {
				hb.ST.Body.Hungriness -= 10 * FruitFoodValueMultiplier
			}
		}
	case CREATECLAN:
		var bestH *Agent
		if len(hb.ST.Neighbours) > 1 {
			bestH = hb.ST.BestMatchHuman()
		} else if len(hb.ST.Neighbours) == 1 {
			bestH = hb.ST.Neighbours[0]
		} else {
			hb.ST.StackAction = append(hb.ST.StackAction, MOVE)
			break
		}
		if !bestH.Terminated {
			select {
			case bestH.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "CREATECLAN", commOut: hb.ST.AgentCommIn}:
				select {
				case res := <-hb.ST.AgentCommIn:
					if res.Action == "ACCEPTCLAN" {
						clanID := fmt.Sprintf("clan-%s", strings.Split(hb.ST.ID, "-")[1])
						clan := &Clan{ID: clanID, members: []*Agent{bestH}, chief: hb.ST}
						hb.ST.Clan = clan
						bestH.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "INVITECLAN", commOut: hb.ST.AgentCommIn}
					}
				case <-time.After(30 * time.Millisecond):
				}
			case <-time.After(30 * time.Millisecond):

			}
		}
	case CREATEVOTENEWMEMBER:
		hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "VoteNewPerson", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
		hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
		hb.ST.ComIn = <-hb.ST.ComOut.commOut
		if hb.ST.ComIn.Valid {
			hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "VoteYes", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
			hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
			hb.ST.ComIn = <-hb.ST.ComOut.commOut
		}
	case VOTE:
		if Randomizer.Intn(2) >= 1 {
			hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "VoteYes", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
		} else {
			hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "VoteNo", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
		}
		hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
		hb.ST.ComIn = <-hb.ST.ComOut.commOut

	case GETRESULT:
		hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "GetResult", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
		hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
		hb.ST.ComIn = <-hb.ST.ComOut.commOut
		if hb.ST.ComIn.Valid {
			hb.ST.Looking4Someone = true
		} else {
			hb.ST.Looking4Someone = false
		}
	case LOOK4SOMEONE:
		var bestH *Agent
		if len(hb.ST.Neighbours) > 1 {
			bestH = hb.ST.BestMatchHuman()
		} else if len(hb.ST.Neighbours) == 1 {
			bestH = hb.ST.Neighbours[0]
		} else {
			hb.ST.StackAction = append(hb.ST.StackAction, MOVE)
			break
		}
		if !bestH.Terminated {
			select {
			case bestH.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "INVITECLAN", commOut: hb.ST.AgentCommIn}:
				select {
				case res := <-hb.ST.AgentCommIn:
					if res.Action == "ACCEPTCLAN" {
						hb.ST.Looking4Someone = false
					} else {
						hb.ST.Action = MOVE
					}
				case <-time.After(30 * time.Millisecond):
				}
			case <-time.After(30 * time.Millisecond):

			}
		}
	case ASK4PROCREATE:
		if !hb.ST.Procreate.Partner.Terminated {
			select {
			case hb.ST.Procreate.Partner.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "PROCREATE", commOut: hb.ST.AgentCommIn}:
				select {
				case res := <-hb.ST.AgentCommIn:
					if res.Action == "ACCEPTPROCREATE" {
						hb.ST.Procreate.Valide = true
					} else {
						hb.ST.Procreate.Partner = nil
						hb.ST.Procreate.Timer = 100
					}
				case <-time.After(30 * time.Millisecond):
					hb.ST.Procreate.Partner = nil
					hb.ST.Procreate.Timer = 100
				}
			case <-time.After(30 * time.Millisecond):
				hb.ST.Procreate.Partner = nil
				hb.ST.Procreate.Timer = 100
			}
		} else {
			hb.ST.Procreate.Partner = nil
			hb.ST.Procreate.Timer = 100
		}
	case PROCREATE:
		if hb.ST.Type == 'F' {
			hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "procreate", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
			hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
			hb.ST.ComIn = <-hb.ST.ComOut.commOut
			if !hb.ST.ComIn.Valid {
				hb.ST.StackAction = append(hb.ST.StackAction, MOVE)
			}
		}
		hb.ST.Procreate.Valide = false
		hb.ST.Procreate.Partner = nil
		hb.ST.Procreate.Timer = 100
		hb.ST.Procreate.IsHome = false
		hb.ST.StackAction = append(hb.ST.StackAction, MOVE)
	case FIGHT:
		if hb.ST.Opponent != nil {
			if !hb.ST.Opponent.Terminated {
				select {
				case hb.ST.Opponent.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "FIGHT", commOut: hb.ST.AgentCommIn}:
					select {
					case res := <-hb.ST.AgentCommIn:
						if res.Action == "OKFIGHT" {
							StrengthOpp := hb.ST.Opponent.Stats.Strength
							StrengthAg := hb.ST.Stats.Strength
							ThrowRandom := Randomizer.Float64()
							DifForce := math.Abs(float64(StrengthAg) - float64(StrengthOpp))
							ProbaVictoireAgt1 := 1 / (1 + math.Pow(2, DifForce/10))

							if ThrowRandom < ProbaVictoireAgt1 {
								fmt.Println("\033[96mAgent\033[0m", hb.ST.ID, "\033[96mfought and wins against\033[0m", hb.ST.Opponent.ID)
								hb.ST.Opponent.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "YOULOSE", commOut: hb.ST.AgentCommIn}
								hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "transfer-inventory", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
								hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
								hb.ST.Opponent.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "LOOTED", commOut: hb.ST.AgentCommIn}
							} else {
								fmt.Println("\033[96mAgent\033[0m", hb.ST.Opponent.ID, "\033[96mfought and wins against\033[0m", hb.ST.ID)
								hb.ST.Opponent.AgentCommIn <- AgentComm{Agent: hb.ST, Action: "YOUWIN", commOut: hb.ST.AgentCommIn}
								res2 := <-hb.ST.AgentCommIn
								if res2.Action == "LOOTED" {
									hb.ST.ComOut = agentToManager{AgentID: hb.ST.ID, Action: "die", Pos: hb.ST.Position, commOut: make(chan managerToAgent)}
									hb.ST.Board.AgentManager.messIn <- hb.ST.ComOut
								}
							}
						} else {
							hb.ST.Opponent = nil
							hb.ST.Fightcooldown = 300
						}
					case <-time.After(30 * time.Millisecond):
					}
				case <-time.After(30 * time.Millisecond):

				}
			}
		}
	default:
		fmt.Println("Should not be here")
	}

}
*/
/*
func (hb *SecurityBehavior) GetNeighboursWithinAcuity() []*Hexagone {
	neighbours := hb.SE.Board.GetNeighbours(*hb.SE.Position)
	visited := make(map[*Hexagone]bool)
	for i := 1; i < hb.SE.Stats.Acuity; i++ {
		for _, neighbour := range neighbours {
			if neighbour == nil {
				continue
			}
			if _, ok := visited[neighbour]; !ok {
				visited[neighbour] = true
				for _, neigbour2 := range hb.SE.Board.GetNeighbours(*neighbour) {
					if distance(*hb.SE.Hut.Position, *neigbour2) <= 5 {
						neighbours = append(neighbours, neigbour2)
					}
				}
			}
		}
	}

	return neighbours
}
/*
func (hb *SecurityBehavior) Deliberate() {
	hb.SE.Action = NOOP

	/** Stacked actions **/
/*
	if len(hb.SE.StackAction) > 0 {
		hb.SE.Action = hb.SE.StackAction[0]
		hb.SE.StackAction = hb.SE.StackAction[1:]
		return
	}

	/** In Hut actions **/
/*
	if hb.SE.Position.Position == hb.SE.Hut.Position.Position {
		hb.DeliberateAtHut()
		if hb.SE.Action != NOOP {
			return
		}
	}

	if hb.SE.Body.Age > 5 {
		if hb.SE.Body.Thirstiness > 80 || hb.SE.Body.Hungriness > 80 {
			if !hb.SE.MovingToTarget {
				hb.SE.Action = MOVE
				return
			}
		}
		if !hb.SE.MovingToTarget {
			hb.SE.Action = MOVE
			return
		}
	}

}
*/
/*
func (hb *SecurityBehavior) DeliberateAtHut() {
	/** If he is tired and have a home, he should sleep **/ /*
	if hb.SE.Body.Tiredness >= 1 {
		hb.SE.Action = SLEEP
		return
	}

	/** If he is hungry and have food in home, he should eat **/ /*
	if hb.SE.Body.Hungriness > 80 {
		if slices.Contains(hb.SE.HutInventoryVision, ANIMAL) || slices.Contains(hb.SE.HutInventoryVision, FRUIT) {
			hb.SE.Action = EATFROMHOME
			return
		} else if hb.SE.Body.Age > 5 {
			hb.SE.Action = MOVE
		}
	}

	/** If he has stuff in inventory, he should store it **/ /*
	if hb.SE.Inventory.Weight > 0 {
		hb.SE.Action = STOREATHOME
		return
	}
}
*/
/*
func (hb *SecurityBehavior) Act() {
	switch hb.SE.Action {
	case NOOP:
		hb.SE.Body.Tiredness -= 1
	case MOVE:
		if !hb.SE.MovingToTarget {
			var targetHexagon *Hexagone
			targetHexagon = hb.SE.Target
			if hb.SE.Hut != nil {
				if hb.SE.Body.Tiredness > 80 {
					targetHexagon = hb.SE.Hut.Position
				} else if hb.SE.Body.Hungriness > 80 && (slices.Contains(hb.SE.HutInventoryVision, ANIMAL) || slices.Contains(hb.SE.HutInventoryVision, FRUIT)) {
					targetHexagon = hb.SE.Hut.Position
				}
			}

			if targetHexagon == nil {
				surroundingHexagons := hb.GetNeighboursWithinAcuity()
				targetHexagon = hb.SE.BestMove(surroundingHexagons)
			}

			res := AStar(*hb.SE, *targetHexagon)
			hb.SE.CurrentPath = createPath(res, targetHexagon)
			if len(hb.SE.CurrentPath) < 2 {
				hb.SE.CurrentPath = nil
				break
			}
			hb.SE.CurrentPath = hb.SE.CurrentPath[:len(hb.SE.CurrentPath)-2]
			hb.SE.Target = targetHexagon
			hb.SE.MovingToTarget = true
		}

		if hb.SE.MovingToTarget && len(hb.SE.CurrentPath) > 0 {
			nextHexagon := hb.SE.CurrentPath[len(hb.SE.CurrentPath)-1]
			hb.SE.MoveToHexagon(hb.SE.Board.Cases[nextHexagon.X][nextHexagon.Y])
			hb.SE.CurrentPath = hb.SE.CurrentPath[:len(hb.SE.CurrentPath)-1]
		}

		/* Next move stacking */
/*
		if hb.SE.MovingToTarget && len(hb.SE.CurrentPath) > 0 {
			hb.SE.StackAction = append(hb.SE.StackAction, MOVE)
		}

		if hb.SE.Position.Position == hb.SE.Target.Position {
			if hb.SE.Target.Type != NONE {
				hb.SE.StackAction = append(hb.SE.StackAction, GET)
			}
			hb.SE.Target = nil
			hb.SE.MovingToTarget = false
		}
	case GET:
		if hb.SE.Position.Type != NONE {
			hb.SE.ComOut = agentToManager{AgentID: hb.SE.ID, Action: "get", Pos: hb.SE.Position, commOut: make(chan managerToAgent)}
			hb.SE.Board.AgentManager.messIn <- hb.SE.ComOut
			hb.SE.ComIn = <-hb.SE.ComOut.commOut
			if hb.SE.ComIn.Valid {
				hb.SE.UpdateState(hb.SE.ComIn.Resource)
			}
		}
	case SLEEP:
		if hb.SE.Body.Tiredness >= 1 {
			hb.SE.Body.Tiredness -= 3
			// hb.ST.Body.Hungriness += 0.5
			// hb.ST.Body.Thirstiness += 0.5
			hb.SE.StackAction = append(hb.SE.StackAction, SLEEP)
		}
	case STOREATHOME:
		hb.SE.ComOut = agentToManager{AgentID: hb.SE.ID, Action: "store-at-home", Pos: hb.SE.Position, commOut: make(chan managerToAgent)}
		hb.SE.Board.AgentManager.messIn <- hb.SE.ComOut
		hb.SE.ComIn = <-hb.SE.ComOut.commOut
		if hb.SE.ComIn.Valid {
			hb.SE.Inventory.Weight = 0
		}
	case EATFROMHOME:
		hb.SE.ComOut = agentToManager{AgentID: hb.SE.ID, Action: "eat-from-home", Pos: hb.SE.Position, commOut: make(chan managerToAgent)}
		hb.SE.Board.AgentManager.messIn <- hb.SE.ComOut
		hb.SE.ComIn = <-hb.SE.ComOut.commOut
		if hb.SE.ComIn.Valid {
			if hb.SE.ComIn.Resource == ANIMAL {
				hb.SE.Body.Hungriness -= 10 * AnimalFoodValueMultiplier
			} else {
				hb.SE.Body.Hungriness -= 10 * FruitFoodValueMultiplier
			}
		}
	default:
		fmt.Println("Should not be here")
	}

}
*/
