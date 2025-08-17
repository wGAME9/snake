package snake

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	row    = 10
	column = 9
)

type board struct {
	image *ebiten.Image
	snake *snake
	food  *food

	score int
}

func newBoard() *board {
	width, height := row*tileSize, column*tileSize
	return &board{
		image: ebiten.NewImage(width, height),
		snake: newSnake(width, height),
		food:  newFood(width, height),
	}
}

func (*board) size() (int, int) {
	return row * tileSize, column * tileSize
}

func (b *board) update() error {
	if !b.snake.setDirection() {
		return nil
	}

	b.snake.update()

	if b.gameOver() {
		return gameOver
	}

	if b.foodEaten() {
		b.snake.grow(b.food)
		b.score++
		b.food = newFood(b.size())
		fmt.Println("Food eaten!")
	}

	return nil
}

func (b *board) draw(screen *ebiten.Image) {
	if b.image == nil {
		b.image = ebiten.NewImage(b.size())
	}

	for i := range 10 {
		for j := range 9 {
			var color color.RGBA

			if (i+j)%2 == 0 {
				color = green
			} else {
				color = lightGreen
			}

			x := i * tileSize
			y := j * tileSize

			vector.DrawFilledRect(
				b.image,
				float32(x), float32(y),
				tileSize, tileSize,
				color,
				false,
			)
		}
	}

	b.snake.draw(b.image)
	b.food.draw(b.image)

	op := &ebiten.DrawImageOptions{}
	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	bw, bh := b.image.Bounds().Dx(), b.image.Bounds().Dy()
	x := (sw - bw) / 2
	y := (sh - bh) / 2
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(b.image, op)

	snakeX, snakeY := b.snake.currentPosition()
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Head: %d, %d", snakeX, snakeY), 10, 10)
	foodX, foodY := b.food.currentPosition()
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Food: %d, %d", foodX, foodY), 10, 20)
}

func (b *board) foodEaten() bool {
	snakeX, snakeY := b.snake.currentPosition()
	snakeDirection := b.snake.currentDirection()
	foodX, foodY := b.food.currentPosition()

	hitTop := (snakeDirection == directionDown) &&
		(snakeX == foodX && snakeY+tileSize == foodY)
	hitBottom := (snakeDirection == directionUp) &&
		(snakeX == foodX && snakeY == foodY+tileSize)
	hitLeft := (snakeDirection == directionRight) &&
		(snakeX+tileSize == foodX && snakeY == foodY)
	hitRight := (snakeDirection == directionLeft) &&
		(snakeX == foodX+tileSize && snakeY == foodY)

	return hitTop || hitBottom || hitLeft || hitRight
}

func (b *board) gameOver() bool {
	return b.snakeHitTheWall() || b.snake.hitSelf()
}

func (b *board) snakeHitTheWall() bool {
	snakeDirection := b.snake.currentDirection()
	snakeX, snakeY := b.snake.currentPosition()

	boardWidth, boardHeight := b.size()

	snakeHitTop := (snakeDirection == directionUp) && (snakeY <= 0)
	snakeHitBottom := (snakeDirection == directionDown) && (snakeY+tileSize >= boardHeight)
	snakeHitRight := (snakeDirection == directionRight) && (snakeX+tileSize >= boardWidth)
	snakeHitLeft := (snakeDirection == directionLeft) && (snakeX <= 0)

	return snakeHitTop || snakeHitBottom || snakeHitLeft || snakeHitRight
}
