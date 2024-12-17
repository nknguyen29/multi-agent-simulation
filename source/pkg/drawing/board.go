package drawing

import (
	"encoding/json"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"image/color"
	"math/rand"
	"os"
	"simulation-soiree/source/pkg/types"
)

type TilemapLayerJSON struct {
	Data   []int `json:"data"`
	Width  int   `json:"width"`
	Height int   `json:"height"`
}

type TilemapJSON struct {
	Layers []TilemapLayerJSON `json:"layers"`
}

func NewTilemapJSON(filepath string) (*TilemapJSON, error) {
	contents, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var tilemapJSON TilemapJSON
	err = json.Unmarshal(contents, &tilemapJSON)
	if err != nil {
		return nil, err
	}

	return &tilemapJSON, nil
}

func DrawBoard(screen *ebiten.Image, board *TilemapJSON) {
	screen.Fill(color.RGBA{R: 50, G: 50, B: 50, A: 255})

	opts := ebiten.DrawImageOptions{}

	for _, layer := range board.Layers {
		for index, id := range layer.Data {
			x := index % layer.Width
			y := index / layer.Width

			x *= 16
			y *= 16

			srcX := (id - 1) % 176
			srcY := (id - 1) / 176

			srcX *= 16
			srcY *= 16

			opts.GeoM.Translate(float64(x), float64(y))

			//opts.GeoM.Translate(s.Cam.X, s.Cam.Y)

			screen.DrawImage(
				imgTileSheet.SubImage(image.Rect(srcX, srcY, srcX+16, srcY+16)).(*ebiten.Image),
				&opts,
			)

			opts.GeoM.Reset()
		}
	}
	/*
		for i := 0; i < 50; i++ {
			vector.StrokeLine(screen,
				float32((i)*16),
				float32(0),
				float32((i)*16),
				float32(50*16), 1, colornames.Black, false)

			vector.StrokeLine(screen,
				float32(0),
				float32((i)*16),
				float32(50*16),
				float32((i)*16), 1, colornames.Black, false)
		}
	*/
}

func DrawAgents(screen *ebiten.Image, agts []*types.Agent, board *types.Board) {
	opts := ebiten.DrawImageOptions{}

	rand.Shuffle(len(agts), func(i, j int) {
		agts[i], agts[j] = agts[j], agts[i]
	})
	for _, agt := range agts {

		savePos := agt.Position
		agt.Position.Position.X += rand.Intn(2)
		agt.Position.Position.X -= rand.Intn(2)
		agt.Position.Position.Y += rand.Intn(2)
		agt.Position.Position.Y -= rand.Intn(2)

		if board.IsValidCell(agt.Position) {
			opts.GeoM.Translate(float64(agt.Position.Position.X*16), float64(agt.Position.Position.Y*16))
			//opts.GeoM.Translate(s.cam.X, s.cam.Y)

			agtSprite := getAgentSprite(agt.SpriteNum)

			screen.DrawImage(
				agtSprite.SubImage(
					image.Rect(0, 0, 16, 16),
				).(*ebiten.Image),
				&opts,
			)
		} else {
			agt.Position = savePos
		}

		//DrawAgentNeighbor(screen, agt.Position.Position.X, agt.Position.Position.Y)

		opts.GeoM.Reset()
	}
}
