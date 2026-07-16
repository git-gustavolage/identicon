package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand"
	"os"
	"time"
)

const (
	GridSize = 5
	CellSize = 70
	Border = 35
	ImageSize = GridSize * CellSize + Border * 2
	OutDir = "./images/"
	MinCells = 2
	MaxCells = 15
)

type Cell struct {
	X int;
	Y int;
	Color color.RGBA;
}

func main() {
	fill := randomRGBA()
	var cells []Cell
	count := rand.Intn(MaxCells)
	if count < MinCells {
    	count = MinCells
	}

	for range count {
		cell := RandomCell(fill)
		cells = append(cells, cell)
	}

	for _, cell := range(cells) {
		mirrored := MirrorX(cell)
		cells = append(cells, mirrored)
	}

	printGrid(cells)
	DrawImage(cells)
}

func RandomCell(color color.RGBA) Cell {
	max := GridSize
	return  Cell {
		X: rand.Intn(max),
		Y: rand.Intn(max),
		Color: color,
	}
}

func MirrorX(cell Cell) Cell {
	cell.X = GridSize - 1 - cell.X
	return cell
}

func printGrid(cells []Cell) {

	grid := make(map[[2]int]bool)

	for _, cell := range cells {
		grid[[2]int{cell.X, cell.Y}] = true
	}

	for row := range GridSize {
		for col := range GridSize {
			if grid[[2]int{col, row}] {
				fmt.Print(" X ");
			} else {
				fmt.Print(" - ");
			}
		}
		fmt.Print("\n")
	}
}

func DrawImage(cells []Cell) {
	img := image.NewRGBA(image.Rect(0, 0, ImageSize, ImageSize))

	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	for _, cell := range cells {
		x := Border + cell.X*CellSize
		y := Border + cell.Y*CellSize

		rect := image.Rect(x, y, x+CellSize, y+CellSize)

		draw.Draw(img, rect, &image.Uniform{cell.Color}, image.Point{}, draw.Src)
	}

	os.MkdirAll(OutDir, 0755)

	filename := time.Now().Format("20060102_150405") + ".png"
	path := OutDir + "/" + filename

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

func randomRGBA() color.RGBA {
	r := rand.Intn(255)
	g := rand.Intn(255)
	b := rand.Intn(255)

	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}
