package snake

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type food point

func newFood(boardWidth, boardHeight int) *food {
	x := rand.Intn(boardWidth)
	y := rand.Intn(boardHeight)

	if x >= boardWidth-tileSize {
		x = boardWidth - tileSize
	}
	if y >= boardHeight-tileSize {
		y = boardHeight - tileSize
	}

	x = x - (x % tileSize)
	y = y - (y % tileSize)

	return &food{
		x: x,
		y: y,
	}
}

func (f *food) currentPosition() (int, int) {
	return f.x, f.y
}

func (f *food) draw(board *ebiten.Image) {
	vector.DrawFilledRect(
		board,
		float32(f.x+3), float32(f.y+3),
		tileSize-6, tileSize-6,
		color.RGBA{255, 0, 0, 255},
		false,
	)
}
