package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand"
	"os"
	"strings"
	"time"
)

const (
	GridSize = 5
	CellSize = 70
	Border = 35
	ImageSize = GridSize * CellSize + Border * 2
	MinCells = 2
	MaxCells = 15
)

type Cell struct {
	X int;
	Y int;
	Color color.RGBA;
}

func main() {
	config := ParseFlags()

	fill := randomRGBA()
	var cells []Cell

	count := rand.Intn(MaxCells)
	if count < MinCells {
		count = MinCells
	}

	for range count {
		cells = append(cells, randomCell(fill))
	}

	for _, cell := range cells {
		cells = append(cells, mirrorX(cell))
	}

	if !config.Quiet {
		printGrid(cells)
	}

	if config.Save {
		img := DrawImage(cells)
		Save(img, config.Output)
	}
}

func randomCell(color color.RGBA) Cell {
	max := GridSize
	return  Cell {
		X: rand.Intn(max),
		Y: rand.Intn(max),
		Color: color,
	}
}

func mirrorX(cell Cell) Cell {
	cell.X = GridSize - 1 - cell.X
	return cell
}

func printGrid(cells []Cell) {
	grid := make(map[[2]int]bool)

	for _, cell := range cells {
		grid[[2]int{cell.X, cell.Y}] = true
	}

	for row := range GridSize + 2 {
		for col := range GridSize + 2 {

			found := false
			var fill color.RGBA

			for _, cell := range cells {
				if cell.X + 1 == col && cell.Y + 1 == row {
					found = true
					fill = cell.Color
					break
				}
			}

			if found {
				printCell(fill)
			} else {
				printCell(color.RGBA{255, 255, 255, 255})
			}
		}

		fmt.Println()
	}
}

func printCell(c color.RGBA) {
	fmt.Printf("\x1b[48;2;%d;%d;%dm  \x1b[0m", c.R, c.G, c.B)
}

func DrawImage(cells []Cell) *image.RGBA  {
	img := image.NewRGBA(image.Rect(0, 0, ImageSize, ImageSize))

	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	for _, cell := range cells {
		x := Border + cell.X*CellSize
		y := Border + cell.Y*CellSize

		rect := image.Rect(x, y, x+CellSize, y+CellSize)

		draw.Draw(img, rect, &image.Uniform{cell.Color}, image.Point{}, draw.Src)
	}

	return img
}

func Save(img *image.RGBA, output string) {
	if !strings.HasSuffix(output, "/") {
		output = output + "/"
	}

	os.MkdirAll(output, 0755)

	path := output + time.Now().Format("20060102_150405") + ".png"

	file, err := os.Create(path)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		panic(err)
	}

	fmt.Printf("\nimage in %s\n", path)
}

// TODO validate min brightness/contrast (maybe use HSL)
func randomRGBA() color.RGBA {
	r := rand.Intn(255)
	g := rand.Intn(255)
	b := rand.Intn(255)

	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
}
