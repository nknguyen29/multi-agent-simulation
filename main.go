package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"simulation-soiree/source/pkg/simulation"
)

func main() {
	sim := simulation.NewSimulation()

	sim.UI, sim.Selector, sim.AgentDesc = simulation.BuildUI(&sim)
	ebiten.SetTPS(20)
	ebiten.SetWindowSize(1136, 800)

	if err := ebiten.RunGame(&sim); err != nil {
		log.Fatal(err)
	}
}
