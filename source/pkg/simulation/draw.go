package simulation

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
	"image/color"
	"log"
	"simulation-soiree/source/pkg/agent"
	"simulation-soiree/source/pkg/drawing"
)

func (s *Simulation) Draw(screen *ebiten.Image) {
	// Create background
	screen.Fill(s.backgroundColor)

	// Draw base map first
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

	// Convert participants to drawing format
	var selectedParticipant *agent.Participant
	if s.SelectedAgent != "" {
		selectedParticipant = s.findSelectedParticipant()
	}

	// Draw UI and agents
	drawing.DrawUI(screen, tileUIJSON, nil) // selectedParticipant

	// Draw all participants
	if s.Environment != nil && len(s.Environment.AllParticipants) > 0 {
		s.drawParticipants(screen, selectedParticipant)
	}

	// Draw UI overlay last
	if !ebiten.IsKeyPressed(ebiten.KeySpace) {
		s.UI.Draw(screen)
	}
}

func (s *Simulation) drawParticipants(screen *ebiten.Image, selected *agent.Participant) {
	for _, p := range s.Environment.AllParticipants {
		if p.HasLeft() {
			continue
		}

		// Get position from the agent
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

			// Debug: draw path or destination if available
			if p.State.CurrentActivity == "moving" {
				targetX := float32(x*16 + 8)
				targetY := float32(y*16 + 8)
				vector.DrawFilledCircle(screen, targetX, targetY, 3, color.RGBA{R: 255, G: 0, B: 0, A: 255}, false)
			}
		}

		// Determine sprite direction based on movement
		movingDirection := 0 // default facing down
		if p.State.CurrentActivity == "moving" {
			// For now just use a default moving animation
			movingDirection = 1
		}

		// Draw participant sprite
		sprite := drawing.GetAgentSprite(p.Agent.SpriteNum)
		drawing.DrawAgentSprite(screen, x, y, movingDirection, 0, sprite)
	}

	// Draw security agents
	for _, sa := range s.Environment.SecurityAgents {
		x := sa.Position.X
		y := sa.Position.Y

		sprite := drawing.GetAgentSprite(9) // Special sprite for security
		drawing.DrawAgentSprite(screen, x, y, 0, 0, sprite)
	}

	// Draw paths in debug mode
	if s.Debug {
		for _, p := range s.Environment.AllParticipants {
			if p.State.CurrentActivity == "moving" {
				x := float32(p.Position.X*16 + 8)
				y := float32(p.Position.Y*16 + 8)
				vector.DrawFilledCircle(screen, x, y, 2, color.RGBA{R: 0, G: 255, B: 0, A: 255}, false)
			}
		}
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
