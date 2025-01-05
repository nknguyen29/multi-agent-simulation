package drawing

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
	"log"
)

// DrawAgentSprite draws a sprite at the given tile coordinates
func DrawAgentSprite(screen *ebiten.Image, tileX, tileY, direction, frame int, sprite *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}

	// Convert tile coordinates to screen coordinates
	screenX := float64(tileX * 16) // 16 is tile size
	screenY := float64(tileY * 16)

	op.GeoM.Translate(screenX, screenY)

	// Select the appropriate sprite frame based on direction and animation frame
	spriteX := direction * 16 // 16 pixels per frame
	spriteY := frame * 16

	screen.DrawImage(
		sprite.SubImage(image.Rect(spriteX, spriteY, spriteX+16, spriteY+16)).(*ebiten.Image),
		op,
	)
}

// GetAgentSprite loads the appropriate sprite sheet for an agent
func GetAgentSprite(id int) *ebiten.Image {
	// if id between 0 and 9, then retrieves the sprite, if not, retrieves the 9th sprite
	if id < 0 || id > 9 {
		id = 9
	}
	sprite, _, err := ebitenutil.NewImageFromFile(fmt.Sprintf("assets/characters/studentSprite%d.png", id))
	if err != nil {
		log.Fatal(err)
	}

	return sprite
}

func GetUISprite() *ebiten.Image {
	tilesheet, _, err := ebitenutil.NewImageFromFile(fmt.Sprintf("assets/UI/SpriteSheet.png"))
	if err != nil {
		log.Fatal(err)
	}

	return tilesheet
}

// DrawLine draws a line between two points with specified width and color
func DrawLine(screen *ebiten.Image, x1, y1, x2, y2, width float32, color color.Color) {
	vector.StrokeLine(screen, x1, y1, x2, y2, width, color, false)
}
