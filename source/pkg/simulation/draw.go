package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
	"image"
	"log"
	"math/rand"
	"simulation-soiree/source/pkg/agent"
	"simulation-soiree/source/pkg/drawing"
)

func (s *Simulation) Draw(screen *ebiten.Image) {
	// Camera controls
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		s.cameraX += 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		s.cameraX -= 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		s.cameraY += 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		s.cameraY -= 10
	}

	// Draw base map
	tilemapJSON, err := drawing.NewTilemapJSON("assets/map/mapParking.json")
	if err != nil {
		log.Fatal(err)
	}
	drawing.DrawBoard(screen, tilemapJSON)

	// Draw UI elements
	tileUIJSON, err := drawing.NewTilemapJSON("assets/UI/uiMap.json")
	if err != nil {
		log.Fatal(err)
	}

	// Draw participants and agents
	if s.SelectedAgent != "" {
		selectedParticipant := s.findSelectedParticipant()
		drawing.DrawUI(screen, tileUIJSON, &selectedParticipant.Agent)
		s.drawParticipants(screen, selectedParticipant)
	} else {
		drawing.DrawUI(screen, tileUIJSON, nil)
		s.drawParticipants(screen, nil)
	}

	if !ebiten.IsKeyPressed(ebiten.KeySpace) {
		// TODO: Draw UI
		s.UI.Draw(screen)
	}
}

func (s *Simulation) findSelectedParticipant() *agent.Participant {
	for _, p := range s.Environment.AllParticipants {
		if p.Agent.String() == s.SelectedAgent {
			return p
		}
	}
	return nil
}

func getAgentSprite(id int) *ebiten.Image {
	return drawing.GetAgentSprite(id)
}

func drawImage(screen *ebiten.Image, x, y int, moving bool, frame int, scale float64, img *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x*16), float64(y*16))

	// Select the appropriate sprite frame based on movement
	spriteX := 0
	if moving {
		spriteX = 16
	}

	screen.DrawImage(img.SubImage(
		image.Rect(spriteX, frame*16, spriteX+16, frame*16+16),
	).(*ebiten.Image), op)
}

func (s *Simulation) drawParticipants(screen *ebiten.Image, selected *agent.Participant) {
	for _, p := range s.Environment.AllParticipants {
		if p.HasLeft() {
			continue
		}

		x := p.Position.X
		y := p.Position.Y

		// Highlight selected participant
		if p == selected {
			vector.DrawFilledRect(screen,
				float32(x*16-2),
				float32(y*16-2),
				20, 20,
				colornames.Aliceblue,
				false)
		}

		// Draw participant sprite
		spriteIndex := rand.Intn(14) + 1
		sprite := getAgentSprite(spriteIndex)
		isMoving := p.State.CurrentActivity == "moving"
		drawImage(screen, x, y, isMoving, 0, 1, sprite)
	}

	// Draw security agents
	for _, sa := range s.Environment.SecurityAgents {
		x := sa.Position.X
		y := sa.Position.Y

		sprite := getAgentSprite(9) // Use a specific sprite for security
		drawImage(screen, x, y, false, 0, 1, sprite)
	}
}
