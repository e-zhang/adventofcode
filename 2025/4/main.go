package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

var test bool

func init() {
	flag.BoolVar(&test, "test", false, "read test file")
}

func max(start, end int, bank string) int {
	max := start
	for i := start; i < end; i++ {
		if int(bank[i]-'0') > int(bank[max]-'0') {
			max = i
		}
	}
	return max
}

type Coord struct {
	x int
	y int
}

func main() {
	flag.Parse()

	fname := "input"
	if test {
		fname = "test"
	}
	f, err := os.Open(fname)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(f)
	grid := [][]byte{}
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []byte(line))
	}

	fmt.Println(len(Accessible(grid)))

	// part 2
	part2 := 0
	for {
		toRemove := Accessible(grid)
		if len(toRemove) == 0 {
			break
		}
		for _, c := range toRemove {
			grid[c.x][c.y] = '.'
		}
		part2 += len(toRemove)
	}
	fmt.Println(part2)
}

func Accessible(grid [][]byte) []Coord {
	coords := []Coord{}

	for r, row := range grid {
		for c, cell := range row {
			n := 0
			if cell != '@' {
				continue
			}

			for _, d := range []Coord{
				{-1, -1},
				{-1, 0},
				{-1, 1},
				{0, -1},
				{0, 1},
				{1, -1},
				{1, 0},
				{1, 1},
			} {
				x := r + d.x
				y := c + d.y

				if x < 0 || x >= len(row) {
					continue
				}
				if y < 0 || y >= len(grid) {
					continue
				}

				if grid[x][y] == '@' {
					n++
				}
			}

			if n < 4 {
				coords = append(coords, Coord{r, c})
			}
		}
	}
	return coords
}
