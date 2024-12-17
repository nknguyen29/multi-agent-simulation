package types

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Board struct {
	Cases        [][]*Cell
	AgentManager *AgentManager
}

type configmapJSON struct {
	Data [][]int `json:"data"`
}

func transpose(slice [][]int) [][]int {
	xl := len(slice[0])
	yl := len(slice)
	result := make([][]int, xl)
	for i := range result {
		result[i] = make([]int, yl)
	}
	for i := 0; i < xl; i++ {
		for j := 0; j < yl; j++ {
			result[i][j] = slice[j][i]
		}
	}
	return result
}

func getCaseType(x, y int, configMapJSON configmapJSON) CellType {

	switch configMapJSON.Data[x][y] {
	case 0:
		return NONE
	case 1:
		return WALL
	case 2:
		return BAR
	case 3:
		return FOOD
	case 4:
		return MUSIC
	case 5:
		return TOILETTE
	case 6:
		return CHILL
	default:
		log.Fatal("Err")
	}

	return NONE
}

func NewBoard() *Board {
	cases := make([][]*Cell, 0)
	for x := 0; x < 50; x++ {
		cases = append(cases, make([]*Cell, 50))
	}
	agents := make([]*Agent, 0)

	return &Board{
		Cases:        cases,
		AgentManager: NewAgentManager(cases, make(chan agentToManager, 100000), agents),
	}
}

func (b *Board) Generate() {
	contents, err := os.ReadFile("assets/map/mapConfig.json")
	if err != nil {
		log.Fatal(err)
	}

	var configMapJSON configmapJSON
	err = json.Unmarshal(contents, &configMapJSON)
	if err != nil {
		log.Fatal(err)
	}

	configMapJSON.Data = transpose(configMapJSON.Data)

	for x := 0; x < 50; x++ {
		for y := 0; y < 50; y++ {
			b.Cases[x][y] = &Cell{ //Invert x and y to match map display
				Position: &Point2D{
					X: x,
					Y: y,
				},
				Type: getCaseType(x, y, configMapJSON),
			}
		}
	}
}

func (b *Board) GetNeighbours(cell Cell) []*Cell {
	neighbours := make([]*Cell, 0)

	addIfExist := func(x, y int) {
		if x >= 0 && x < 50 && y >= 0 && y < 50 {
			neighbours = append(neighbours, b.Cases[x][y])
		}
	}

	addIfExist(cell.Position.X-1, cell.Position.Y)
	addIfExist(cell.Position.X, cell.Position.Y-1)
	addIfExist(cell.Position.X+1, cell.Position.Y)
	addIfExist(cell.Position.X, cell.Position.Y+1)

	return neighbours
}

func (b *Board) IsValidCell(cell *Cell) bool {
	if cell == nil {
		return false
	}

	fmt.Println("Cell:", cell)

	if b.Cases[cell.Position.X][cell.Position.X].Type == WALL {
		fmt.Println("Wall hit")
		return false
	}

	if cell.Position.X < 0 || cell.Position.X >= 49 || cell.Position.Y < 0 || cell.Position.Y >= 49 {
		fmt.Println("false")
		return false
	}

	fmt.Println("true")
	return true
}
