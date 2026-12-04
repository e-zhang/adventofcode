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

type Coord struct {
	r int
	c int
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
	grid := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, line)
	}

	part1(grid)
	part2(grid)
	Pascals(grid)
}

func part1(grid []string) {
	beams := []Coord{}
	for i, c := range grid[0] {
		if c == 'S' {
			beams = []Coord{{0, i}}
			break
		}
	}

	splits := 0
	for _, row := range grid[1:] {
		next := []Coord{}
		seen := map[Coord]struct{}{}
		for _, b := range beams {
			n := Coord{b.r + 1, b.c}
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = struct{}{}
			if row[b.c] == '^' {
				splits++
				next = append(next, Coord{n.r, n.c - 1}, Coord{n.r, n.c + 1})
			} else {
				next = append(next, n)
			}
		}
		// fmt.Println(next)
		beams = next
	}

	fmt.Println(splits)
}

func part2(grid []string) {
	start := Coord{}
	for i, c := range grid[0] {
		if c == 'S' {
			start = Coord{0, i}
			break
		}
	}

	state := map[Coord]int{}
	timelines := Move(start, grid, state)

	fmt.Println(timelines)
}

func Move(pos Coord, grid []string, state map[Coord]int) int {
	if pos.r >= len(grid) {
		return 1
	}

	if t, ok := state[pos]; ok {
		return t
	}

	n := Coord{pos.r + 1, pos.c}

	t := 0
	if grid[pos.r][pos.c] == '^' {
		t = Move(Coord{pos.r, pos.c - 1}, grid, state) + Move(Coord{pos.r, pos.c + 1}, grid, state)
	} else {
		t = Move(n, grid, state)
	}
	state[pos] = t
	return t
}

func Pascals(grid []string) {
	beams := make([]int, len(grid[0]))
	for i, c := range grid[0] {
		if c == 'S' {
			beams[i] = 1
			break
		}
	}

	var splits int
	for _, row := range grid[1:] {
		for c, b := range beams {
			if b == 0 {
				continue
			}

			if row[c] != '^' {
				continue
			}

			splits++
			beams[c-1] += b
			beams[c+1] += b
			beams[c] = 0
		}
	}

	fmt.Println(splits)

	var sum int
	for _, b := range beams {
		sum += b
	}
	fmt.Println(sum)
}
