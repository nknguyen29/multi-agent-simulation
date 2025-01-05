package drawing

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"log"
)

var imgTileSheet, imgFoodSheet, imgUISheet *ebiten.Image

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
