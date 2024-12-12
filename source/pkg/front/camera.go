package front

type Camera struct {
	X, Y float64
}

func NewCamera(x, y float64) *Camera {
	return &Camera{
		X: x,
		Y: y,
	}
}
func (c *Camera) MoveCamera(posX, posY float64) {
	c.X = -posX
	c.Y = -posY
}
