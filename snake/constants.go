package snake

import "image/color"

const (
	directionUp = iota
	directionDown
	directionLeft
	directionRight

	boardWidth  = 160
	boardHeight = 120
	tileSize    = 30
	speed       = 7
)

var (
	snakeColor      = color.RGBA{77, 92, 223, 255}
	green           = color.RGBA{162, 205, 76, 255}
	lightGreen      = color.RGBA{170, 211, 82, 255}
	backgroundColor = color.RGBA{88, 127, 52, 255}
)
