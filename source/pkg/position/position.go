package position

import "fmt"

// Position dans l'environnement
type Position struct {
	X int
	Y int
}

func (p Position) String() string {
	return fmt.Sprintf("Position{X: %d, Y: %d}", p.X, p.Y)
}

func (p *Position) Deplacer(dx, dy int) {
	p.X += dx
	p.Y += dy
}
