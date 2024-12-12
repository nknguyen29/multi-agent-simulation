package types

type Board struct {
	Cases        [][]*Cell
	XMax         int
	YMax         int
	AgentManager *AgentManager
}

func NewBoard() *Board {
	cases := make([][]*Cell, 0)
	for x := 0; x < 50; x++ {
		cases = append(cases, make([]*Cell, 50))
	}
	agents := make([]*Agent, 0)

	return &Board{
		Cases:        cases,
		XMax:         50,
		YMax:         50,
		AgentManager: NewAgentManager(cases, make(chan agentToManager, 100000), agents),
	}
}

func (b *Board) Generate() {
	for x := 0; x < b.XMax; x++ {
		for y := 0; y < b.YMax; y++ {
			b.Cases[x][y] = &Cell{
				Position: &Point2D{
					X: x,
					Y: y,
				},
			}
		}
	}
}

func (b *Board) GetNeighbours(cell Cell) []*Cell {
	neighbours := make([]*Cell, 0)

	addIfExist := func(x, y int) {
		if x >= 0 && x < b.XMax && y >= 0 && y < b.YMax {
			neighbours = append(neighbours, b.Cases[x][y])
		}
	}

	if cell.Position.Y%2 == 0 {
		addIfExist(cell.Position.X+1, cell.Position.Y+1)
		addIfExist(cell.Position.X, cell.Position.Y-1)
		addIfExist(cell.Position.X+1, cell.Position.Y-1)
		addIfExist(cell.Position.X-1, cell.Position.Y)
		addIfExist(cell.Position.X+1, cell.Position.Y)
		addIfExist(cell.Position.X, cell.Position.Y+1)
	} else {
		addIfExist(cell.Position.X-1, cell.Position.Y)
		addIfExist(cell.Position.X, cell.Position.Y-1)
		addIfExist(cell.Position.X+1, cell.Position.Y)
		addIfExist(cell.Position.X-1, cell.Position.Y+1)
		addIfExist(cell.Position.X-1, cell.Position.Y-1)
		addIfExist(cell.Position.X, cell.Position.Y+1)
	}
	return neighbours
}

func (b *Board) isValidCell(cell *Cell) bool {
	if cell == nil {
		return false
	}

	if cell.Position.X < 0 || cell.Position.X >= b.XMax || cell.Position.Y < 0 || cell.Position.Y >= b.YMax {
		return false
	}

	if cell.Position.X == 9 && (cell.Position.Y < 31 || cell.Position.Y > 33) {
		return false
	}

	return true
}
