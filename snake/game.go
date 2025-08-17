package snake

import (
	"errors"

	"github.com/hajimehoshi/ebiten/v2"
)

func NewGame() *game {
	return &game{
		isGameOver: false,
		board:      newBoard(),
		speed:      speed,
	}
}

type game struct {
	isGameOver bool
	board      *board

	tick  int
	speed int
}

func (g *game) restart() {
	g.isGameOver = false
	g.board = newBoard()
}

func (g *game) Size() (int, int) {
	return 600, 450
}

func (g *game) Update() error {
	if g.isGameOver {
		if ebiten.IsKeyPressed(ebiten.KeyR) {
			g.restart()
		}
		return nil
	}

	g.tick++
	if g.tick%g.speed != 0 {
		return nil
	}

	if err := g.board.update(); err != nil {
		if errors.Is(err, gameOver) {
			g.isGameOver = true
		} else {
			return err
		}
	}

	// shouldGenNewFood, err := g.snake.update(g.food)
	// if err != nil {
	// 	if errors.Is(err, gameOver) {
	// 		g.isGameOver = true
	// 	} else {
	// 		return err
	// 	}
	// }

	// if shouldGenNewFood {
	// 	g.score++
	// 	g.food = newFood()
	// }

	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	// if g.boardImage == nil {
	// 	g.boardImage = ebiten.NewImage(g.board.size())
	// }

	screen.Fill(backgroundColor)

	// g.board.draw(g.boardImage)
	// g.snake.draw(g.boardImage)
	// g.food.draw(g.boardImage)

	// op := &ebiten.DrawImageOptions{}
	// sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	// bw, bh := g.boardImage.Bounds().Dx(), g.boardImage.Bounds().Dy()
	// x := (sw - bw) / 2
	// y := (sh - bh) / 2
	// op.GeoM.Translate(float64(x), float64(y))
	// screen.DrawImage(g.boardImage, op)

	g.board.draw(screen)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.Size()
}
