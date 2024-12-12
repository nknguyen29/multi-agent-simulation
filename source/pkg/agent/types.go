package agent

import (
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
