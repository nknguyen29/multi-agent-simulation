package agent

import "simulation-soiree/source/pkg/environnement"

// Agent générique
type Agent struct {
	ChampVision int
	Position    environnement.Position
}

func (a *Agent) Deplacer(newPosition environnement.Position) {
	a.Position = newPosition
}

// Définition d'un agent de sécurité
type AgentSecurite struct {
	Agent
	ZoneAssignee *environnement.Zone
}

func (as *AgentSecurite) SurveillerZone() {
	// Exemple : vérifier les participants trop ivres
}

func (as *AgentSecurite) VirerParticipant(p *Participant) {
	as.ZoneAssignee.RetirerParticipant(p)
}

func (as *AgentSecurite) ControlerEntree(p *Participant) bool {
	return p.NbBoissonsApportees == 0
}

func (as *AgentSecurite) FaireRonde() {
	// Logique de déplacement autour de la zone
}
