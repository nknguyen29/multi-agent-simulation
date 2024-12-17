package types

import (
	"fmt"
)

type Cell struct {
	Position *Point2D
	Type     CellType
	Agents   []*Agent
}

func (h *Cell) ToString() string {
	return fmt.Sprintf("%d:%d", h.Position.X, h.Position.Y)
}

type Point2D struct {
	X int
	Y int
}
