# Go Identicon

A simple identicon generator written in Go.

This project generates GitHub-inspired identicons by placing randomly generated cells on a grid and mirroring them to create unique pixel-art avatars.

![Example](images/example.png)

> **Note:** This project is inspired by the visual style of GitHub identicons but is an independent implementation built from scratch.

## Features

* Random color generation
* 5×5 grid layout
* PNG image generation
* Zero external dependencies (uses only Go's standard library)

## Example

Each execution generates a new image similar to:

```text
 -  X  -  X  -
 X  -  X  -  X
 -  -  X  -  -
 X  -  X  -  X
 -  X  -  X  -
```

which is rendered as a PNG image.

## Getting Started

### Requirements

* Go 1.24 or newer

### Clone the repository

```bash
git clone https://github.com/<git-gustavolage>/identicon.git
cd identicon
```

### Run

```bash
go run .
```

The generated image will be saved in the `images/` directory.

## How It Works

1. A random number of cells is generated.
2. Each cell receives a random position within a 5×5 grid.
3. Every cell is mirrored horizontally to produce a symmetrical pattern.
4. A random RGB color is assigned.
5. The final image is rendered as a PNG using Go's standard `image` package.

## Customization

You can easily modify the constants at the top of `main.go`:

```go
const (
    GridSize  = 5
    CellSize  = 70
    Border    = 35
    ImageSize = GridSize * CellSize + Border * 2
)
```
