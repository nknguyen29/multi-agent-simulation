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
