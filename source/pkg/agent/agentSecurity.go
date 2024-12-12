package agent

import (
	"fmt"
	"math"
	"simulation-soiree/source/pkg/position"
	"time"
)

// Agent de sécurité
type AgentSecurite struct {
	Agent
	ZoneAssignee     *Zone
	DerniereRonde    time.Time
	IntervalleRonde  time.Duration
	PointsPatrouille []PointPatrouille
	PointCourant     int
}

// Méthodes de l'AgentSecurite
func (as *AgentSecurite) initialiserPointsPatrouille() {
	zoneCenter := as.ZoneAssignee.Position

	as.PointsPatrouille = []PointPatrouille{
		{
			Position: position.Position{X: zoneCenter.X - RAYON_RONDE, Y: zoneCenter.Y - RAYON_RONDE},
			Temps:    5 * time.Second,
		},
		{
			Position: position.Position{X: zoneCenter.X + RAYON_RONDE, Y: zoneCenter.Y - RAYON_RONDE},
			Temps:    5 * time.Second,
		},
		{
			Position: position.Position{X: zoneCenter.X + RAYON_RONDE, Y: zoneCenter.Y + RAYON_RONDE},
			Temps:    5 * time.Second,
		},
		{
			Position: position.Position{X: zoneCenter.X - RAYON_RONDE, Y: zoneCenter.Y + RAYON_RONDE},
			Temps:    5 * time.Second,
		},
	}
}

func (as *AgentSecurite) FaireRonde() {
	if len(as.PointsPatrouille) == 0 {
		as.initialiserPointsPatrouille()
	}

	pointCible := as.PointsPatrouille[as.PointCourant]

	dx := pointCible.Position.X - as.Position.X
	dy := pointCible.Position.Y - as.Position.Y
	distance := math.Sqrt(float64(dx*dx + dy*dy))

	if distance < VITESSE_DEPLACEMENT {
		as.PointCourant = (as.PointCourant + 1) % len(as.PointsPatrouille)
		time.Sleep(pointCible.Temps)
	} else {
		newX := as.Position.X + int(float64(dx)/distance*VITESSE_DEPLACEMENT)
		newY := as.Position.Y + int(float64(dy)/distance*VITESSE_DEPLACEMENT)
		as.Position = position.Position{X: newX, Y: newY}
	}

	as.verifierParticipantsProximite()
}

func (as *AgentSecurite) verifierParticipantsProximite() {
	for _, participant := range as.ZoneAssignee.Participants {
		distance := as.CalculerDistance(participant.Position)
		if distance <= float64(as.ChampVision) {
			if participant.Etat.NiveauIvresse > SEUIL_CRITIQUE_IVRESSE {
				as.VirerParticipant(participant)
			}
		}
	}
}

func (as *AgentSecurite) SurveillerZone() {
	if time.Since(as.DerniereRonde) >= as.IntervalleRonde {
		as.FaireRonde()
		as.DerniereRonde = time.Now()
	}

	for _, participant := range as.ZoneAssignee.Participants {
		if participant.Etat.NiveauIvresse > SEUIL_CRITIQUE_IVRESSE {
			as.VirerParticipant(participant)
		}
	}
}

func (as *AgentSecurite) VirerParticipant(p *Participant) {
	as.ZoneAssignee.RetirerParticipant(p)
	p.Partir()
}

func (as *AgentSecurite) ControlerEntree(p *Participant) bool {
	return len(p.BoissonsApportees) == 0
}

func (as AgentSecurite) String() string {
	return fmt.Sprintf("AgentSecurite{Agent: %v, ZoneAssignee: %v}", as.Agent, as.ZoneAssignee)
}
