package drawing

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
	"image/color"
)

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
