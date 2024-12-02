package position

// Position dans l'environnement
type Position struct {
	X int
	Y int
}

func (p *Position) Deplacer(dx, dy int) {
	p.X += dx
	p.Y += dy
}
