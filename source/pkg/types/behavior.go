package types

import (
	"fmt"
	"math/rand"
)

type HumanActions interface {
	Deliberate()
	Act()
}

type StudentBehavior struct {
	ST *Agent
}

type SecurityBehavior struct {
	SE *Agent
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

func (stb *StudentBehavior) Act() {
	switch stb.ST.Action {
	case NOOP:
		stb.ST.Body.Thirstiness -= 1
		stb.ST.Body.Hungriness -= 1
	case MOVE:
		if !stb.ST.MovingToTarget {
			var targetCell *Cell
			targetCell = stb.ST.Target

			if targetCell == nil {
				memorizedCells := make([]*Cell, 0)
				for _, v := range stb.ST.MapVision {
					for _, v2 := range v {
						if v2.Position.X != -1 && v2.Position.Y != -1 {
							cell := v2
							memorizedCells = append(memorizedCells, &cell)
						}
					}
				}
				targetCell = stb.ST.BestMove(memorizedCells)
			}

			res := AStar(*stb.ST, *targetCell)
			stb.ST.CurrentPath = createPath(res, targetCell)
			if len(stb.ST.CurrentPath) < 2 {
				stb.ST.CurrentPath = nil
				break
			}
			stb.ST.CurrentPath = stb.ST.CurrentPath[:len(stb.ST.CurrentPath)-2]
			stb.ST.Target = targetCell
			stb.ST.MovingToTarget = true
		}

		if stb.ST.MovingToTarget && len(stb.ST.CurrentPath) > 0 {
			nextCell := stb.ST.CurrentPath[len(stb.ST.CurrentPath)-1]

			if nextCell.X-stb.ST.Position.Position.X < 0 {
				stb.ST.MovingDirection = 2
			} else if nextCell.X-stb.ST.Position.Position.X > 0 {
				stb.ST.MovingDirection = 3
			} else if nextCell.Y-stb.ST.Position.Position.Y > 0 {
				stb.ST.MovingDirection = 0
			} else if nextCell.Y-stb.ST.Position.Position.Y < 0 {
				stb.ST.MovingDirection = 1
			}

			stb.ST.MoveToCell(stb.ST.Board.Cases[nextCell.X][nextCell.Y])
			stb.ST.CurrentPath = stb.ST.CurrentPath[:len(stb.ST.CurrentPath)-1]

			stb.ST.FrameCount++

			if stb.ST.FrameCount == 3 {
				stb.ST.FrameCount = 0
			}
		}

		/** Next move stacking **/
		if stb.ST.MovingToTarget && len(stb.ST.CurrentPath) > 0 {
			if stb.ST.Body.Drunkenness > 50 {
				randMove := rand.Intn(2)
				if randMove == 1 {
					stb.ST.StackAction = append(stb.ST.StackAction, MOVE)
				} else {
					stb.ST.StackAction = append(stb.ST.StackAction, NOOP)
				}
			} else {
				stb.ST.StackAction = append(stb.ST.StackAction, MOVE)
			}
		}

		if stb.ST.Position.Position == stb.ST.Target.Position {
			if stb.ST.Target.Type != NONE {
				switch stb.ST.Target.Type {
				case FOOD:
					stb.ST.StackAction = append(stb.ST.StackAction, EAT)
				case MUSIC:
					stb.ST.StackAction = append(stb.ST.StackAction, DANCE)
				case BAR:
					stb.ST.StackAction = append(stb.ST.StackAction, DRINK)
				case TOILETTE:
					stb.ST.StackAction = append(stb.ST.StackAction, PEE)
				}
			}
			stb.ST.Target = nil
			stb.ST.MovingToTarget = false
		}
	case EAT:
		if stb.ST.Body.Hungriness >= 1 {
			stb.ST.Body.Hungriness -= 60
			stb.ST.Body.Thirstiness += 3
			stb.ST.Body.Drunkenness -= 5
			stb.ST.StackAction = append(stb.ST.StackAction, NOOP)
			stb.ST.StackAction = append(stb.ST.StackAction, MOVE)
		}
	case DANCE:
		if stb.ST.Body.DanceDesire >= 1 {
			stb.ST.Body.DanceDesire -= 3
			stb.ST.Body.Thirstiness += 2
			stb.ST.Body.Hungriness += 0.5
			stb.ST.StackAction = append(stb.ST.StackAction, NOOP)
			stb.ST.StackAction = append(stb.ST.StackAction, NOOP)
			stb.ST.StackAction = append(stb.ST.StackAction, MOVE)
		}
	case DRINK:
		if stb.ST.Body.Thirstiness >= 1 {
			stb.ST.Body.Thirstiness = 0
			stb.ST.Body.PeeNeed += 25
			stb.ST.Body.Drunkenness += 10
			stb.ST.StackAction = append(stb.ST.StackAction, NOOP)
			stb.ST.StackAction = append(stb.ST.StackAction, MOVE)
		}
	case PEE:
		if stb.ST.Body.PeeNeed >= 1 {
			stb.ST.Body.PeeNeed = 0
			stb.ST.Body.Thirstiness += 5
			stb.ST.Body.Drunkenness -= 2
			stb.ST.StackAction = append(stb.ST.StackAction, NOOP)
			stb.ST.StackAction = append(stb.ST.StackAction, MOVE)
		}
	default:
		fmt.Println("Should not be here")
	}

}
