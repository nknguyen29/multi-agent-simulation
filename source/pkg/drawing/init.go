package drawing

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"log"
)

var imgTileSheet *ebiten.Image

var imgUISheet *ebiten.Image

func getAgentSprite(id int) *ebiten.Image {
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

func init() {
	tilesheet, _, err := ebitenutil.NewImageFromFile("assets/map/tilesets/tilesheet.png")
	if err != nil {
		log.Fatal(err)
	}
	imgTileSheet = tilesheet

	uisheet, _, err := ebitenutil.NewImageFromFile("assets/UI/SpriteSheet.png")
	if err != nil {
		log.Fatal(err)
	}
	imgUISheet = uisheet
}
