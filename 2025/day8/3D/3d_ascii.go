package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	WIDTH  = 120
	HEIGHT = 60
)

type Vec3 struct {
	X, Y, Z float64
}

type Canvas struct {
	width  int
	height int
	buffer [][]rune
}

func NewCanvas(w, h int) *Canvas {
	buffer := make([][]rune, h)
	for i := range buffer {
		buffer[i] = make([]rune, w)
	}
	return &Canvas{width: w, height: h, buffer: buffer}
}

func (c *Canvas) Clear() {
	for y := 0; y < c.height; y++ {
		for x := 0; x < c.width; x++ {
			c.buffer[y][x] = ' '
		}
	}
}

func (c *Canvas) Set(x, y int, ch rune) {
	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		c.buffer[y][x] = ch
	}
}

func (c *Canvas) DrawLine(x0, y0, x1, y1 int, ch rune) {
	dx := x1 - x0
	dy := y1 - y0
	steps := max(abs(dx), abs(dy))

	if steps == 0 {
		c.Set(x0, y0, ch)
		return
	}

	xIncr := float64(dx) / float64(steps)
	yIncr := float64(dy) / float64(steps)

	x, y := float64(x0), float64(y0)
	for i := 0; i <= steps; i++ {
		c.Set(int(x+0.5), int(y+0.5), ch)
		x += xIncr
		y += yIncr
	}
}

func (c *Canvas) Render() {
	var sb strings.Builder
	sb.WriteString("\033[H") // Move cursor to home
	for y := 0; y < c.height; y++ {
		sb.WriteString(string(c.buffer[y]))
		sb.WriteRune('\n')
	}
	fmt.Print(sb.String())
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func project(p Vec3, w, h int) (int, int) {
	x := int((p.X/p.Z + 1) / 2 * float64(w))
	y := int((1 - (p.Y/p.Z+1)/2) * float64(h))
	return x, y
}

func translateZ(p Vec3, dz float64) Vec3 {
	return Vec3{X: p.X, Y: p.Y, Z: p.Z + dz}
}

func rotateXZ(p Vec3, angle float64) Vec3 {
	c := math.Cos(angle)
	s := math.Sin(angle)
	return Vec3{
		X: p.X*c - p.Z*s,
		Y: p.Y,
		Z: p.X*s + p.Z*c,
	}
}

func main() {
	// Clear screen and hide cursor
	fmt.Print("\033[2J\033[? 25l")
	defer fmt.Print("\033[?25h")

	vertices := []Vec3{
		{0.25, 0.25, 0.25},
		{-0.25, 0.25, 0.25},
		{-0.25, -0.25, 0.25},
		{0.25, -0.25, 0.25},
		{0.25, 0.25, -0.25},
		{-0.25, 0.25, -0.25},
		{-0.25, -0.25, -0.25},
		{0.25, -0.25, -0.25},
	}

	edges := [][]int{
		{0, 1, 2, 3, 0},                // Front
		{4, 5, 6, 7, 4},                // Back
		{0, 4}, {1, 5}, {2, 6}, {3, 7}, // Connecting edges
	}

	canvas := NewCanvas(WIDTH, HEIGHT)
	angle := 0.0
	const FPS = 30

	for {
		canvas.Clear()
		angle += math.Pi / FPS

		for _, edge := range edges {
			for i := 0; i < len(edge)-1; i++ {
				v1 := vertices[edge[i]]
				v2 := vertices[edge[i+1]]

				v1 = rotateXZ(v1, angle)
				v1 = translateZ(v1, 1.0)
				x1, y1 := project(v1, WIDTH, HEIGHT)

				v2 = rotateXZ(v2, angle)
				v2 = translateZ(v2, 1.0)
				x2, y2 := project(v2, WIDTH, HEIGHT)

				canvas.DrawLine(x1, y1, x2, y2, '█')
			}
		}

		canvas.Render()
		time.Sleep(time.Second / FPS)
	}
}
