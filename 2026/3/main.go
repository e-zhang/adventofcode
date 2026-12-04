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

	grid := []string{}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, line)
	}

	squares1 := 0
	squares2 := 0
	for r, row := range grid {
		for c, col := range row {
			if col != '#' {
				continue
			}

			for dx := 1; c+dx < len(row); dx++ {
				if row[c+dx] != '#' {
					continue
				}

				if r+dx >= len(grid) {
					continue
				}

				if grid[r+dx][c] != '#' || grid[r+dx][c+dx] != '#' {
					continue
				}

				squares1 += 1
			}

			for dx := 1; dx < len(row); dx++ {
				for dy := 1; dy < len(grid); dy++ {
					if r-dy < 0 {
						continue
					}
					if c+dx >= len(row) || c+dx+dy >= len(row) {
						continue
					}

					if r+dx >= len(grid) {
						continue
					}

					if grid[r-dy][c+dx] != '#' {
						continue
					}

					if grid[r-dy+dx][c+dx+dy] != '#' {
						continue
					}

					if grid[r+dx][c+dy] != '#' {
						continue
					}

					squares2 += 1
				}
			}

		}
	}

	fmt.Println(squares1)
	fmt.Println(squares1 + squares2)

}
