package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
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

	waypoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		program := scanner.Text()

		fmt.Println(program, distance(program, waypoints))

		x := rearrange(program, waypoints)
		fmt.Println(x, distance(x, waypoints))
	}

}

func distance(program string, waypoints []rune) int {
	start := 0
	d := 0
	for _, instruction := range program {
		i := index(waypoints, instruction)
		d += (i - start)
		if i <= start {
			d += len(waypoints)
		}

		start = i
	}

	return d
}

func rearrange(s string, costs []rune) string {
	rs := []rune(s)

	sort.Slice(rs, func(i, j int) bool {
		x := index(costs, rs[i])
		if x == 0 {
			x = len(costs)
		}
		y := index(costs, rs[j])
		if y == 0 {
			y = len(costs)
		}
		return x > y
	})

	return string(rs)
}

func index(chars []rune, c rune) int {
	for i, ch := range chars {
		if c == ch {
			return i
		}
	}

	panic(c)
}
