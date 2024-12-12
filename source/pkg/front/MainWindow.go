package front

/*
var DIRNAME, _ = os.Getwd()

type Sprite struct {
	Img          *ebiten.Image
	X, Y, Dx, Dy float64
}

type Game struct {
	Player       *Sprite
	Sprites      []*Sprite
	TilemapJSON  *TilemapJSON
	TilemapImage *ebiten.Image
	Cam          *Camera
	Colliders    []image.Rectangle

	CameraX, cameraY float64
	ZoomFactor       int
}

func (g *Game) Update() error {

	g.Player.Dx = 0.0
	g.Player.Dy = 0.0
	//react to key
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.Player.Dx -= 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.Player.Dx += 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		g.Player.Dy -= 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyDown) {
		g.Player.Dy += 2
	}

	g.Player.X += g.Player.Dx
	g.Player.Y += g.Player.Dy

	for _, collider := range g.Colliders {
		if collider.Overlaps(
			image.Rect(
				int(g.Player.X),
				int(g.Player.Y),
				int(g.Player.X)+16,
				int(g.Player.Y)+16,
			),
		) {
			if g.Player.Dy > 0.0 {
				g.Player.Y = float64(collider.Min.Y) - 16.0
			} else if g.Player.Dy < 0.0 {
				g.Player.Y = float64(collider.Max.Y)
			}
			if g.Player.Dx > 0.0 {
				g.Player.X = float64(collider.Min.X) - 16.0
			} else if g.Player.Dx < 0.0 {
				g.Player.X = float64(collider.Max.X)
			}
		}
	}

	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.CameraX += 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.CameraX -= 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.cameraY += 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.cameraY -= 10
	}

	if ebiten.IsKeyPressed(ebiten.KeyComma) {
		g.ZoomFactor += 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyPeriod) {
		g.ZoomFactor -= 2
	}

	g.Cam.MoveCamera(g.CameraX, g.cameraY)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 50, G: 50, B: 50, A: 255})

	opts := ebiten.DrawImageOptions{}

	for _, layer := range g.TilemapJSON.Layers {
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

			opts.GeoM.Translate(g.Cam.X, g.Cam.Y)

			screen.DrawImage(
				g.TilemapImage.SubImage(image.Rect(srcX, srcY, srcX+16, srcY+16)).(*ebiten.Image),
				&opts,
			)

			opts.GeoM.Reset()
		}
	}

	opts.GeoM.Translate(g.Player.X, g.Player.Y)

	//Draw Player
	screen.DrawImage(
		g.Player.Img.SubImage(
			image.Rect(0, 0, 16, 16),
		).(*ebiten.Image),
		&opts,
	)

	opts.GeoM.Reset()

	for _, sprite := range g.Sprites {
		sprite.X += 0.5
		sprite.Y += 0.3
		opts.GeoM.Translate(sprite.X, sprite.Y)
		//opts.GeoM.Translate(g.Cam.X, g.Cam.Y)

		screen.DrawImage(
			sprite.Img.SubImage(
				image.Rect(0, 0, 16, 16),
			).(*ebiten.Image),
			&opts,
		)

		opts.GeoM.Reset()
	}

	for _, collider := range g.Colliders {
		vector.StrokeRect(
			screen,
			float32(collider.Min.X),
			float32(collider.Min.Y),
			float32(collider.Dx()),
			float32(collider.Dy()), 1.0, color.RGBA{R: 255, A: 100}, true,
		)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {

	if 320+g.ZoomFactor < 1 {
		screenWidth = 320
	} else {
		screenWidth = 320 + g.ZoomFactor
	}

	if 240+g.ZoomFactor < 1 {
		screenHeight = 240
	} else {
		screenHeight = 240 + g.ZoomFactor
	}
	return screenWidth, screenHeight
}

func StartFront() {

	ebiten.SetWindowSize(1080, 720)
	ebiten.SetWindowTitle("Hello, World!")

	playerImg, _, err := ebitenutil.NewImageFromFile(filepath.Join(DIRNAME, "source/pkg/front/assets/characters/studentSprite4.png"))
	if err != nil {
		//Handle
		log.Fatal(err)
	}

	tilemapImage, _, err := ebitenutil.NewImageFromFile(filepath.Join(DIRNAME, "source/pkg/front/assets/map/tilesets/tilesheet.png"))

	tilemapJSON, err := NewTilemapJSON(filepath.Join(DIRNAME, "source/pkg/front/assets/map/mapParking.json"))
	if err != nil {
		log.Fatal(err)
	}

	sprite1, _, err := ebitenutil.NewImageFromFile(filepath.Join(DIRNAME, fmt.Sprintf("source/pkg/front/assets/characters/studentSprite%d.png", rand.Intn(10))))
	if err != nil {
		//Handle
		log.Fatal(err)
	}
	sprite2, _, err := ebitenutil.NewImageFromFile(filepath.Join(DIRNAME, fmt.Sprintf("source/pkg/front/assets/characters/studentSprite%d.png", rand.Intn(10))))
	if err != nil {
		//Handle
		log.Fatal(err)
	}
	sprite3, _, err := ebitenutil.NewImageFromFile(filepath.Join(DIRNAME, fmt.Sprintf("source/pkg/front/assets/characters/studentSprite%d.png", rand.Intn(10))))
	if err != nil {
		//Handle
		log.Fatal(err)
	}

	game := Game{
		Player: &Sprite{
			Img: playerImg,
			X:   15 * 16,
			Y:   15 * 16,
		},
		Sprites: []*Sprite{
			{
				Img: sprite1,
				X:   175,
				Y:   175,
			},
			{
				Img: sprite2,
				X:   200,
				Y:   175,
			},
			{
				Img: sprite3,
				X:   225,
				Y:   175,
			},
		},
		TilemapJSON:  tilemapJSON,
		TilemapImage: tilemapImage,
		Cam:          NewCamera(0, 0),
		Colliders: []image.Rectangle{
			image.Rect(9*16, 0, 9*16+16, 31*16),
			image.Rect(9*16, 34*16, 9*16+16, 43*16),
			image.Rect(9*16, 45*16, 9*16+16, 45*16+16),
			image.Rect(9*16, 46*16, 50*16, 46*16+16),
			image.Rect(20*16, 24*16, 29*16+16, 36*16+16),
			image.Rect(38*16, 24*16, 49*16+16, 36*16+16),
		},
	}

	if err := ebiten.RunGame(&game); err != nil {
		log.Fatal(err)
	}
}
*/
