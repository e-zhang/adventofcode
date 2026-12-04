package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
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

	scanner := bufio.NewScanner(f)
	devices := map[string][]string{}
	for scanner.Scan() {
		line := scanner.Text()

		tokens := strings.Split(line, ": ")
		d := tokens[0]
		out := strings.Split(tokens[1], " ")
		devices[d] = out
	}

	seen := map[string]int{}
	fmt.Println(paths("you", "out", devices, seen))

	part2 := 0
	for _, path := range [][][]string{
		{{"svr", "dac"}, {"dac", "fft"}, {"fft", "out"}},
		{{"svr", "fft"}, {"fft", "dac"}, {"dac", "out"}},
	} {
		total := 1
		for _, seg := range path {
			seen = map[string]int{}
			n := paths(seg[0], seg[1], devices, seen)
			total *= n
		}
		part2 += total
	}
	fmt.Println(part2)

	// seen = map[string]struct{}{}
	// fmt.Println(paths("svr", "out", devices, seen, []string{"fft", "dac"}))
}

func paths(start string, out string, devices map[string][]string, seen map[string]int) int {
	if start == out {
		return 1
	}

	if v, ok := seen[start+"-"+out]; ok {
		return v
	}

	outs := devices[start]
	n := 0
	for _, o := range outs {
		n += paths(o, out, devices, seen)
		seen[start+"-"+out] = n
	}
	return n
}
