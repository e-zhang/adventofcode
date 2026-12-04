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

type Shape struct {
	cells []string
}

func (s *Shape) Size() int {
	n := 0
	for _, r := range s.cells {
		for _, c := range r {
			if c == '#' {
				n++
			}
		}
	}

	return n
}

type Region struct {
	x          int
	y          int
	quantities []int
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
	shapes := []Shape{}
	regions := []Region{}
	isShape := false
	var curr Shape
	for scanner.Scan() {
		line := scanner.Text()

		if isShape {
			if line == "" {
				isShape = false
				shapes = append(shapes, curr)
				curr = Shape{}
			} else {
				curr.cells = append(curr.cells, line)
			}
			continue
		}

		tokens := strings.Split(line, ": ")
		if strings.Contains(tokens[0], "x") {
			sz := strings.Split(tokens[0], "x")
			x, _ := strconv.Atoi(sz[0])
			y, _ := strconv.Atoi(sz[1])
			q := strings.Split(tokens[1], " ")

			quantities := make([]int, len(q))
			for i := range q {
				quantities[i], _ = strconv.Atoi(q[i])
			}

			regions = append(regions, Region{x, y, quantities})
		} else {
			isShape = true
		}
	}

	count := 0
	for _, r := range regions {
		total := 0
		for i, q := range r.quantities {
			total += q * shapes[i].Size()
		}

		if total <= (r.x * r.y) {
			fmt.Println("possible", total, r.x*r.y)
			count++
		}
	}
	fmt.Println(count)
}
