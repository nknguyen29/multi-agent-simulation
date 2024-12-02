package agent

import (
	"fmt"
	"simulation-soiree/source/pkg/environnement"
	"simulation-soiree/source/pkg/objet"
	"simulation-soiree/source/pkg/position"
)

// Agent générique
type Agent struct {
	ChampVision int
	Position    position.Position
}

// Agent de sécurité
type AgentSecurite struct {
	Agent
	ZoneAssignee *Zone
}

// Définition des zones
type Zone struct {
	Type         environnement.TypeZone
	CapaciteMax  int
	Stands       []*objet.Stand
	Participants []*Participant
	Position     position.Position
}

type ProfilParticipant struct {
	EnvieIvresse      float64
	EnvieNourriture   float64
	EnvieMusique      float64
	BesoinEspacePerso float64
	EnvieToilette     float64
	Budget            float64
}

// Niveau de satisfaction d'un participant
type NiveauSatisfactionParticipant struct {
	NiveauGlobale     float64
	NiveauIvresse     float64
	NiveauNourriture  float64
	NiveauMusique     float64
	NiveauEspacePerso float64
	NiveauToilette    float64
	NiveauBudget      float64
}

// Participant
type Participant struct {
	Agent
	Profil              ProfilParticipant
	NiveauSatisfaction  NiveauSatisfactionParticipant
	Amis                []*Participant
	NbBoissonsApportees int
}

func (a *Agent) Deplacer(newPosition position.Position) {
	a.Position = newPosition
}

func (as *AgentSecurite) SurveillerZone() {
	// Exemple : vérifier les participants trop ivres
	for _, participant := range as.ZoneAssignee.Participants {
		if participant.NiveauSatisfaction.NiveauIvresse > 0.8 {
			as.VirerParticipant(participant)
		}
	}
}

func (as *AgentSecurite) VirerParticipant(p *Participant) {
	as.ZoneAssignee.RetirerParticipant(p)
}

func (as *AgentSecurite) ControlerEntree(p *Participant) bool {
	return p.NbBoissonsApportees == 0
}

func (as *AgentSecurite) FaireRonde() {
	// Logique de déplacement autour de la zone
	as.Deplacer(position.Position{X: as.Position.X + 1, Y: as.Position.Y + 1})
}

func (z *Zone) AjouterParticipant(p *Participant) bool {
	if len(z.Participants) < z.CapaciteMax {
		z.Participants = append(z.Participants, p)
		return true
	}
	return false
}

func (z *Zone) RetirerParticipant(p *Participant) {
	for i, participant := range z.Participants {
		if participant == p {
			z.Participants = append(z.Participants[:i], z.Participants[i+1:]...)
			break
		}
	}
}

func (z *Zone) AjouterStand(s *objet.Stand) {
	z.Stands = append(z.Stands, s)
}

func (z *Zone) EstPleine() bool {
	return len(z.Participants) >= z.CapaciteMax
}

func (z *Zone) GetCapaciteCourante() int {
	return len(z.Participants)
}

func (a Agent) String() string {
	return fmt.Sprintf("Agent{ChampVision: %d, Position: %s}", a.ChampVision, a.Position)
}

func (as AgentSecurite) String() string {
	return fmt.Sprintf("AgentSecurite{Agent: %s, ZoneAssignee: %s}", as.Agent, as.ZoneAssignee)
}

func (z Zone) String() string {
	return fmt.Sprintf("Zone{Type: %s, CapaciteMax: %d, Stands: %d, Participants: %d, Position: %s}", z.Type, z.CapaciteMax, len(z.Stands), len(z.Participants), z.Position)
}

func (p Participant) String() string {
	return fmt.Sprintf("Participant{Agent: %s, Profil: %+v, NiveauSatisfaction: %+v, Amis: %d, NbBoissonsApportees: %d}", p.Agent, p.Profil, p.NiveauSatisfaction, len(p.Amis), p.NbBoissonsApportees)
}
