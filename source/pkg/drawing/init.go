package drawing

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"log"
)

var imgTileSheet, imgFoodSheet, imgUISheet *ebiten.Image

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

	foodSheet, _, err := ebitenutil.NewImageFromFile("assets/UI/stats/food_items16x16.png")
	if err != nil {
		log.Fatal(err)
	}
	imgFoodSheet = foodSheet
}
