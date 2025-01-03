package main

import (
	"log"
	"simulation-soiree/source/pkg/simulation"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	sim := simulation.NewSimulation()

	sim.UI = simulation.BuildUI(&sim)
	ebiten.SetTPS(20)
	ebiten.SetWindowSize(1136, 800)

	if err := ebiten.RunGame(&sim); err != nil {
		log.Fatal(err)
	}
}
