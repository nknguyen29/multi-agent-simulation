package objet

import "simulation-soiree/source/pkg/environnement"

// Consommable (ex. nourriture, boisson)
type Consommable struct {
	Nom          string
	Prix         float64
	EnvieIvresse float64
	EnvieSatiete float64
}

// Définition d'un stand
type Stand struct {
	Type            string
	Prix            float64
	CapaciteService int
	FileAttente     []*Participant
	Position        environnement.Position
}

func (s *Stand) Servir(p *Participant) {
	if len(s.FileAttente) > 0 {
		s.FileAttente = s.FileAttente[1:]
	}
}

func (s *Stand) AjusterCapacite(nouvelleCapacite int) {
	s.CapaciteService = nouvelleCapacite
}

func (s *Stand) ModifierPrix(nouveauPrix float64) {
	s.Prix = nouveauPrix
}

// Profil d'un participant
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

func (p *Participant) EvaluerSatisfaction() float64 {
	return (p.NiveauSatisfaction.NiveauIvresse +
		p.NiveauSatisfaction.NiveauNourriture +
		p.NiveauSatisfaction.NiveauMusique) / 3
}

func (p *Participant) Consommer(c Consommable) {
	p.NiveauSatisfaction.NiveauIvresse += c.EnvieIvresse
	p.NiveauSatisfaction.NiveauNourriture += c.EnvieSatiete
}

func (p *Participant) AllerToilettes() {
	p.NiveauSatisfaction.NiveauToilette += 100
}

func (p *Participant) PartirSoiree() {
	// Logique pour quitter la soirée
}
