package snake

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type snake struct {
	body      []point
	direction point
}

func newSnake(boardWidth, boardHeight int) *snake {
	startingX := boardWidth / 2
	startingY := boardHeight / 2

	startingX = startingX - (startingX % tileSize)
	startingY = startingY - (startingY % tileSize)

	return &snake{
		body: []point{
			{
				x: startingX,
				y: startingY,
			},
			{
				x: startingX - tileSize,
				y: startingY,
			},
			{
				x: startingX - 2*tileSize,
				y: startingY,
			},
		},
		direction: point{x: 0, y: 0},
	}
}

func (s *snake) update() {
	s.move()
	s.setDirection()
}

func (s *snake) draw(board *ebiten.Image) {
	for _, part := range s.body {
		vector.DrawFilledRect(
			board,
			float32(part.x+2), float32(part.y+2),
			tileSize-4, tileSize-4,
			snakeColor,
			false,
		)
	}
}

func (s *snake) currentPosition() (int, int) {
	head := s.body[0]
	return head.x, head.y
}

func (s *snake) currentDirection() int {
	if s.direction.y < 0 {
		return directionUp
	}

	if s.direction.y > 0 {
		return directionDown
	}

	if s.direction.x < 0 {
		return directionLeft
	}

	if s.direction.x > 0 {
		return directionRight
	}

	return -1
}

func (s *snake) grow(food *food) {
	s.body = append([]point{{x: food.x, y: food.y}}, s.body...)
}

func (s *snake) move() {
	newHead := point{
		x: s.body[0].x + s.direction.x*tileSize,
		y: s.body[0].y + s.direction.y*tileSize,
	}

	s.body = append([]point{newHead}, s.body[:len(s.body)-1]...)
}

func (s *snake) setDirection() bool {
	if ebiten.IsKeyPressed(ebiten.KeyLeft) && s.direction.x == 0 {
		s.direction = point{x: -1, y: 0}
	} else if ebiten.IsKeyPressed(ebiten.KeyRight) && s.direction.x == 0 {
		s.direction = point{x: 1, y: 0}
	} else if ebiten.IsKeyPressed(ebiten.KeyUp) && s.direction.y == 0 {
		s.direction = point{x: 0, y: -1}
	} else if ebiten.IsKeyPressed(ebiten.KeyDown) && s.direction.y == 0 {
		s.direction = point{x: 0, y: 1}
	}
	return s.direction.x != 0 || s.direction.y != 0
}

func (s *snake) hitSelf() bool {
	head := s.body[0]
	for _, part := range s.body[1:] {
		if head.x == part.x && head.y == part.y {
			return true
		}
	}

	return false
}
