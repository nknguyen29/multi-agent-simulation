package drawing

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
	"image/color"
)

/*
func DrawAgent(screen *ebiten.Image, x, y, size float32, ag *typing.Agent) {
	if ag.Race == typing.SAPIENS {
		if ag.Body.Age < 10 {
			drawImage(screen, x, y, size, imgBabySapiens)
		} else {
			drawImage(screen, x, y, size/1.25, imgSapiens)
		}
	} else {
		if ag.Body.Age < 10 {
			drawImage(screen, x, y, size, imgBabyNeanderthal)
		} else {
			drawImage(screen, x, y, size/1.25, imgNeanderthal)
		}
	}
}

*/

func DrawAgentNeighbor(screen *ebiten.Image, xCenter, yCenter int) {
	vector.StrokeLine(screen,
		float32((xCenter+1)*16),
		float32((yCenter+1)*16),
		float32((xCenter+1)*16+16),
		float32((yCenter+1)*16), 1, colornames.Red, false)

	vector.StrokeLine(screen,
		float32((xCenter+1)*16),
		float32((yCenter+1)*16),
		float32((xCenter+1)*16),
		float32((yCenter+1)*16+16), 1, colornames.Red, false)

	vector.StrokeLine(screen,
		float32((xCenter+1)*16+16),
		float32((yCenter+1)*16),
		float32((xCenter+1)*16),
		float32((yCenter+1)*16), 1, colornames.Red, false)

	vector.StrokeLine(screen,
		float32((xCenter+1)*16),
		float32((yCenter+1)*16+16),
		float32((xCenter+1)*16),
		float32((yCenter+1)*16), 1, colornames.Red, false)

}

func DrawAgentPath(background *ebiten.Image, xa, ya, xb, yb float32, color color.Color) {
	vector.StrokeLine(background, xa, ya, xb, yb, 2, color, false)
}
