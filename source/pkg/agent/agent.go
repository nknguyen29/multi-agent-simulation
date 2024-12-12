package agent

import (
	"errors"
	"fmt"
	"math"
	"simulation-soiree/source/pkg/environnement"
	"simulation-soiree/source/pkg/objet"
	"simulation-soiree/source/pkg/position"
	"time"
)

// Constantes
const (
	MAX_IVRESSE            = 100.0
	MAX_SATISFACTION       = 100.0
	SEUIL_CRITIQUE_IVRESSE = 80.0
	SEUIL_DEPART           = 20.0
	DISTANCE_INTERACTION   = 2.0
	VITESSE_DEPLACEMENT    = 1
	RAYON_RONDE            = 5
)

// Types de personnalité
type PersonnaliteType string

const (
	ECONOME  PersonnaliteType = "ECONOME"
	FETARD   PersonnaliteType = "FETARD"
	GOURMAND PersonnaliteType = "GOURMAND"
	SOCIABLE PersonnaliteType = "SOCIABLE"
)

// Points de patrouille pour les agents de sécurité
type PointPatrouille struct {
	Position position.Position
	Temps    time.Duration
}

// Agent générique
type Agent struct {
	ChampVision int
	Position    position.Position
}

// Agent de sécurité
type AgentSecurite struct {
	Agent
	ZoneAssignee     *Zone
	DerniereRonde    time.Time
	IntervalleRonde  time.Duration
	PointsPatrouille []PointPatrouille
	PointCourant     int
}

// Profil statique du participant
type ProfilParticipant struct {
	Personnalite    PersonnaliteType
	SeuilTolerance  float64
	RayonSocial     float64
	TauxMetabolisme float64
	BudgetInitial   float64
}

// État dynamique du participant
type EtatParticipant struct {
	NiveauIvresse       float64
	EnvieBoisson        float64
	EnvieNourriture     float64
	EnvieMusique        float64
	BesoinEspacePerso   float64
	EnvieToilette       float64
	BudgetRestant       float64
	TempsDepuisToilette time.Duration
	EstPartiFlag        bool
}

// Jauges de satisfaction
type SatisfactionJauges struct {
	SatisfactionGlobale    float64
	SatisfactionBoisson    float64
	SatisfactionNourriture float64
	SatisfactionMusique    float64
	SatisfactionEspace     float64
	SatisfactionSociale    float64
	SatisfactionBudget     float64
}

// Participant
type Participant struct {
	Agent
	Profil            ProfilParticipant
	Etat              EtatParticipant
	Satisfaction      SatisfactionJauges
	Amis              []*Participant
	BoissonsApportees []objet.Consommable
	DerniereMiseAJour time.Time
}

// Zone
type Zone struct {
	Type         environnement.TypeZone
	CapaciteMax  int
	Stands       []*objet.Stand
	Participants []*Participant
	Position     position.Position
}

// Méthodes de l'Agent
func (a *Agent) Deplacer(newPosition position.Position) {
	a.Position = newPosition
}

func (a *Agent) CalculerDistance(other position.Position) float64 {
	dx := float64(a.Position.X - other.X)
	dy := float64(a.Position.Y - other.Y)
	return math.Sqrt(dx*dx + dy*dy)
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

// Méthodes du Participant
func (p *Participant) MettreAJourEtat(dt time.Duration) {
	tempsEcoule := time.Since(p.DerniereMiseAJour)

	p.Etat.EnvieBoisson += float64(tempsEcoule.Seconds()) * p.Profil.TauxMetabolisme
	p.Etat.EnvieNourriture += float64(tempsEcoule.Seconds()) * (p.Profil.TauxMetabolisme * 0.5)
	p.Etat.EnvieToilette += float64(tempsEcoule.Seconds()) * (p.Profil.TauxMetabolisme * p.Etat.NiveauIvresse / 100)
	p.Etat.TempsDepuisToilette += tempsEcoule

	p.Etat.NiveauIvresse = math.Max(0, p.Etat.NiveauIvresse-float64(tempsEcoule.Seconds())*0.5)

	p.MettreAJourSatisfaction()

	p.DerniereMiseAJour = time.Now()
}

func (p *Participant) MettreAJourSatisfaction() {
	p.Satisfaction.SatisfactionBoisson = 100 - p.Etat.EnvieBoisson
	p.Satisfaction.SatisfactionNourriture = 100 - p.Etat.EnvieNourriture
	p.Satisfaction.SatisfactionBudget = (p.Etat.BudgetRestant / p.Profil.BudgetInitial) * 100

	p.Satisfaction.SatisfactionGlobale = p.CalculerSatisfactionGlobale()
}

func (p *Participant) CalculerSatisfactionGlobale() float64 {
	poids := p.GetPoidsSelonPersonnalite()

	satisfaction := (p.Satisfaction.SatisfactionBudget*poids["budget"] +
		p.Satisfaction.SatisfactionEspace*poids["espace"] +
		p.Satisfaction.SatisfactionBoisson*poids["boisson"] +
		p.Satisfaction.SatisfactionNourriture*poids["nourriture"] +
		p.Satisfaction.SatisfactionMusique*poids["musique"] +
		p.Satisfaction.SatisfactionSociale*poids["sociale"])

	return math.Min(100, math.Max(0, satisfaction))
}

func (p *Participant) GetPoidsSelonPersonnalite() map[string]float64 {
	switch p.Profil.Personnalite {
	case ECONOME:
		return map[string]float64{
			"budget": 0.4, "espace": 0.2, "boisson": 0.1,
			"nourriture": 0.1, "musique": 0.1, "sociale": 0.1,
		}
	case FETARD:
		return map[string]float64{
			"budget": 0.1, "espace": 0.1, "boisson": 0.3,
			"nourriture": 0.1, "musique": 0.3, "sociale": 0.1,
		}
	case GOURMAND:
		return map[string]float64{
			"budget": 0.2, "espace": 0.1, "boisson": 0.1,
			"nourriture": 0.4, "musique": 0.1, "sociale": 0.1,
		}
	case SOCIABLE:
		return map[string]float64{
			"budget": 0.1, "espace": 0.1, "boisson": 0.1,
			"nourriture": 0.1, "musique": 0.2, "sociale": 0.4,
		}
	default:
		return map[string]float64{
			"budget": 0.2, "espace": 0.2, "boisson": 0.15,
			"nourriture": 0.15, "musique": 0.15, "sociale": 0.15,
		}
	}
}

func (p *Participant) Consommer(c objet.Consommable) error {
	if p.Etat.BudgetRestant < c.Prix {
		return errors.New("budget insuffisant")
	}

	p.Etat.BudgetRestant -= c.Prix
	p.Etat.NiveauIvresse = math.Min(MAX_IVRESSE, p.Etat.NiveauIvresse+c.EnvieIvresse)
	p.Etat.EnvieNourriture = math.Max(0, p.Etat.EnvieNourriture-c.EnvieSatiete)

	return nil
}

func (p *Participant) AllerAuxToilettes() {
	p.Etat.EnvieToilette = 0
	p.Etat.TempsDepuisToilette = 0
}

func (p *Participant) DoitPartir() bool {
	if p.Etat.EstPartiFlag {
		return true
	}

	for _, ami := range p.Amis {
		if ami.Etat.EstPartiFlag {
			return true
		}
	}

	return p.Satisfaction.SatisfactionGlobale < p.Profil.SeuilTolerance
}

func (p *Participant) Partir() {
	p.Etat.EstPartiFlag = true
}

func (p *Participant) EstParti() bool {
	return p.Etat.EstPartiFlag
}

// Méthodes de la Zone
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

func (z *Zone) EstPleine() bool {
	return len(z.Participants) >= z.CapaciteMax
}

// Méthodes String pour l'affichage
func (a Agent) String() string {
	return fmt.Sprintf("Agent{ChampVision: %d, Position: %v}", a.ChampVision, a.Position)
}

func (as AgentSecurite) String() string {
	return fmt.Sprintf("AgentSecurite{Agent: %v, ZoneAssignee: %v}", as.Agent, as.ZoneAssignee)
}

func (z Zone) String() string {
	return fmt.Sprintf("Zone{Type: %v, CapaciteMax: %d, Stands: %d, Participants: %d, Position: %v}",
		z.Type, z.CapaciteMax, len(z.Stands), len(z.Participants), z.Position)
}

func (p Participant) String() string {
	return fmt.Sprintf("Participant{Position: %v, Personnalite: %v, SatisfactionGlobale: %.2f, NiveauIvresse: %.2f, Budget: %.2f}",
		p.Position, p.Profil.Personnalite, p.Satisfaction.SatisfactionGlobale, p.Etat.NiveauIvresse, p.Etat.BudgetRestant)
}
