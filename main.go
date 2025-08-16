package main

import (
	"fmt"
	"time"
)

type point struct {
	x int
	y int
}

const (
	UP = iota
	DOWN
	LEFT
	RIHGT
)
const widht = 40
const height = 20

func main() {
	direction := UP
	//head := point{x: 5, y: 5}
	snake := []point{
		{x: 5, y: 5},
		{x: 4, y: 5},
		{x: 3, y: 5},
	}
	const widht = 40
	const height = 20
	food := point{x: 8, y: 0}
	for {

		snake = Moovement(snake, direction)
		fmt.Print("\033[H\033[2J\033[H")

		for y := 0; y < height; y++ {
			for x := 0; x < widht; x++ {
				if x == snake[0].x && y == snake[0].y {
					fmt.Print("@")
				} else if SnakeBody(snake, x, y) {
					fmt.Print("O")
				} else if x == food.x && y == food.y {
					fmt.Print("*")
				} else {
					fmt.Print(".")
				}
			}
			fmt.Println()

		}
		time.Sleep(200 * time.Millisecond)
	}
}

func SnakeBody(snake []point, x, y int) bool {
	for i := 1; i < len(snake); i++ {
		if snake[i].x == x && snake[i].y == y {
			return true
		}
	}
	return false
}

func Moovement(snake []point, direction int) []point {
	head := snake[0]

	if direction == UP {
		head.y++
	} else if direction == DOWN {
		head.y--
	} else if direction == LEFT {
		head.x--
	} else if direction == RIHGT {
		head.x++
	}

	snake = append([]point{head}, snake...)

	snake = snake[:len(snake)-1]
	return snake
}
