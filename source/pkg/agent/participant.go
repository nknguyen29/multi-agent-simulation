package agent

import (
	"errors"
	"fmt"
	"math"
	"simulation-soiree/source/pkg/objet"
	"time"
)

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

func (p Participant) String() string {
	return fmt.Sprintf("Participant{Position: %v, Personnalite: %v, SatisfactionGlobale: %.2f, NiveauIvresse: %.2f, Budget: %.2f}",
		p.Position, p.Profil.Personnalite, p.Satisfaction.SatisfactionGlobale, p.Etat.NiveauIvresse, p.Etat.BudgetRestant)
}
