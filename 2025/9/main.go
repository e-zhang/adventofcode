package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var test bool

func init() {
	flag.BoolVar(&test, "test", false, "read test file")
}

type Coord struct {
	x int
	y int
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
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

	tiles := []Coord{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		tokens := strings.Split(line, ",")

		x, _ := strconv.Atoi(tokens[0])
		y, _ := strconv.Atoi(tokens[1])
		tiles = append(tiles, Coord{x, y})
	}

	part1 := 0
	part2 := 0
	// seen := map[Coord]bool{}
	for i, t1 := range tiles {
		for j, t2 := range tiles {
			if j <= i {
				continue
			}

			area := (abs(t1.x-t2.x) + 1) * (abs(t1.y-t2.y) + 1)
			if area > part1 {
				part1 = area
			}

			if area < part2 {
				continue
			}

			fmt.Println("Pairs ", t1, t2)
			// if contains(tiles, seen, maxX, maxY, t1.x, t2.y) && contains(tiles, seen, maxX, maxY, t2.x, t1.y) {
			if !crosses(tiles, []Coord{t1, t2}) {
				if area > part2 {
					fmt.Println(t1, t2, area)
					part2 = area
				}
			}
		}
	}

	// printGrid(tiles, maxX, maxY)

	fmt.Println(part1)
	fmt.Println(part2)

}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func between(a, b, c int) bool {
	return c <= b && c >= a || c >= b && c <= a
}

func crosses(tiles []Coord, rect []Coord) bool {
	for i := range tiles {
		t1 := tiles[i]
		t2 := tiles[(i+1)%len(tiles)]

		r1 := rect[0]
		r2 := rect[1]

		if !(max(t1.x, t2.x) <= min(r1.x, r2.x) ||
			min(t1.x, t2.x) >= max(r1.x, r2.x) ||
			max(t1.y, t2.y) <= min(r1.y, r2.y) ||
			min(t1.y, t2.y) >= max(r1.y, r2.y)) {
			return true
		}

	}
	return false
}

func printGrid(tiles []Coord, x, y int) {
	for r := 0; r < y+3; r++ {
		for c := 0; c < x+3; c++ {
			found := false
			for _, t := range tiles {
				if t.x == c && t.y == r {
					found = true
					break
				}
			}
			if found {
				fmt.Printf("#")
			} else {
				fmt.Printf(".")
			}
		}
		fmt.Println()
	}
}
