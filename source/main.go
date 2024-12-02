package main

import (
	"fmt"
	"simulation-soiree/source/pkg/agent"
	"simulation-soiree/source/pkg/environnement"
	"simulation-soiree/source/pkg/objet"
	"simulation-soiree/source/pkg/position"
)

func main() {
	// Initialiser une position
	pos := position.Position{X: 10, Y: 20}

	// Initialiser un stand
	stand := objet.Stand{
		Type:            "Boissons",
		Prix:            2.5,
		CapaciteService: 10,
		Position:        pos,
	}

	// Initialiser un participant
	participant := &agent.Participant{
		Agent: agent.Agent{
			ChampVision: 50,
			Position:    pos,
		},
		Profil: agent.ProfilParticipant{
			EnvieIvresse:      0,
			EnvieNourriture:   5,
			EnvieMusique:      7,
			BesoinEspacePerso: 3,
			EnvieToilette:     2,
			Budget:            20,
		},
		NiveauSatisfaction: agent.NiveauSatisfactionParticipant{
			NiveauGlobale:     8,
			NiveauIvresse:     0,
			NiveauNourriture:  5,
			NiveauMusique:     7,
			NiveauEspacePerso: 3,
			NiveauToilette:    2,
			NiveauBudget:      20,
		},
		Amis:                []*agent.Participant{},
		NbBoissonsApportees: 0,
	}

	// Initialiser une zone
	zone := &agent.Zone{
		Type:         environnement.BAR,
		CapaciteMax:  100,
		Stands:       []*objet.Stand{&stand},
		Participants: []*agent.Participant{participant},
		Position:     pos,
	}

	// Initialiser un agent de sécurité
	agentSecurite := agent.AgentSecurite{
		Agent: agent.Agent{
			ChampVision: 100,
			Position:    pos,
		},
		ZoneAssignee: zone, // Utiliser l'interface pour assigner la zone
	}

	// Afficher les valeurs initialisées
	fmt.Printf("Agent de sécurité: %+v\n", agentSecurite)
	fmt.Printf("Stand: %+v\n", stand)
	fmt.Printf("Participant: %+v\n", participant)
	fmt.Printf("Zone: %+v\n", zone)
}
