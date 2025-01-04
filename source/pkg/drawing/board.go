package drawing

import (
	"encoding/json"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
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

func DrawUI(screen *ebiten.Image, ui *TilemapJSON, agent *types.Agent) {
	opts := ebiten.DrawImageOptions{}

	for _, layer := range ui.Layers {
		for index, id := range layer.Data {
			x := index % layer.Width
			y := index / layer.Width

			x *= 16
			y *= 16

			srcX := (id - 1) % 44
			srcY := (id - 1) / 44

			srcX *= 16
			srcY *= 16

			opts.GeoM.Translate(float64(x), float64(y))

			//opts.GeoM.Translate(s.Cam.X, s.Cam.Y)

			screen.DrawImage(
				imgUISheet.SubImage(image.Rect(srcX, srcY, srcX+16, srcY+16)).(*ebiten.Image),
				&opts,
			)

			opts.GeoM.Reset()
		}
	}

	if agent != nil {
		agtSprite := getAgentSprite(agent.SpriteNum)
		drawImage(screen, 53, 33, agent.MovingDirection, agent.FrameCount, 2, agtSprite)

		drawImage(screen, 55, 37, 2, 0, 1.5, imgFoodSheet)
		drawImage(screen, 55, 40, 1, 0, 1.5, imgFoodSheet)
	}
}

func DrawAgents(screen *ebiten.Image, agts []*types.Agent, agent *types.Agent, drawPath bool) {

	rand.Shuffle(len(agts), func(i, j int) {
		agts[i], agts[j] = agts[j], agts[i]
	})
	for _, agt := range agts {
		x := agt.Position.Position.X
		y := agt.Position.Position.Y

		if agt == agent {
			x0, y0 := agt.Position.Position.X*16, agt.Position.Position.Y*16
			//x1, y1 := agt.Position.Position.X*16+16, agt.Position.Position.Y*16+16

			vector.DrawFilledRect(screen,
				float32(x0-2),
				float32(y0-2),
				float32(20), float32(20), colornames.Aliceblue, false)
			/*
				DrawLine(screen, float32(x0), float32(y0), float32(x0), float32(y1), 10, colornames.Green)
				DrawLine(screen, float32(x0), float32(y0), float32(x1), float32(y0), 10, colornames.Green)
				DrawLine(screen, float32(x1), float32(y0), float32(x1), float32(y1), 10, colornames.Green)
				DrawLine(screen, float32(x0), float32(y1), float32(x1), float32(y1), 10, colornames.Green)

			*/
		}

		agtSprite := getAgentSprite(agt.SpriteNum)
		drawImage(screen, x, y, agt.MovingDirection, agt.FrameCount, 1, agtSprite)

		if (agt.CurrentPath != nil && len(agt.CurrentPath) > 0) && drawPath {
			x0, y0 := agt.Position.Position.X*16+8, agt.Position.Position.Y*16+8
			x1, y1 := agt.CurrentPath[0].X*16+8, agt.CurrentPath[0].Y*16+8
			DrawLine(screen, float32(x0), float32(y0), float32(x1), float32(y1), 2, colornames.Lightgreen)
			for i := 0; i < len(agt.CurrentPath)-1; i++ {
				xa, ya := agt.CurrentPath[i].X*16+8, agt.CurrentPath[i].Y*16+8
				xb, yb := agt.CurrentPath[i+1].X*16+8, agt.CurrentPath[i+1].Y*16+8
				DrawLine(screen, float32(xa), float32(ya), float32(xb), float32(yb), 2, colornames.Lightgreen)
			}
		}
	}
}

func drawImage(screen *ebiten.Image, x, y, pos, frame int, size float32, img *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(size), float64(size))
	op.GeoM.Translate(float64(x*16), float64(y*16))
	screen.DrawImage(img.SubImage(
		image.Rect(pos*16, frame*16, pos*16+16, frame*16+16),
		//image.Rect(0, 0, 16, 16),
	).(*ebiten.Image), op)
	op.GeoM.Reset()
}
