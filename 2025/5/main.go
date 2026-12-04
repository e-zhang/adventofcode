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

func min(x, y int) int {
	if x < y {
		return x
	}
	return y
}

func max(x, y int) int {
	if x > y {
		return x
	}
	return y
}

type Range struct {
	start int
	end   int
}

func (r Range) Contains(x int) bool {
	return x >= r.start && x <= r.end
}

func (r Range) Merge(o Range) Range {
	return Range{min(r.start, o.start), max(r.end, o.end)}
}

func (r Range) Overlap(o Range) bool {
	return r.Contains(o.start) || r.Contains(o.end) ||
		o.Contains(r.start) || o.Contains(r.end)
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
	var ranges []Range

	parseRange := true

	part1 := 0
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			parseRange = false
			continue
		}

		if parseRange {
			r := strings.Split(line, "-")
			s, _ := strconv.Atoi(r[0])
			e, _ := strconv.Atoi(r[1])
			ranges = append(ranges, Range{s, e})
		} else {
			i, _ := strconv.Atoi(line)

			for _, r := range ranges {
				if r.Contains(i) {
					part1++
					break
				}
			}
		}
	}

	fmt.Println(part1)
	merged := MergeRanges(ranges)
	part2 := 0
	for _, r := range merged {
		part2 += r.end - r.start + 1
	}
	fmt.Println(part2)
}

func MergeRanges(ranges []Range) []Range {
	out := []Range{}

	for len(ranges) > 0 {
		remaining := []Range{}
		r := ranges[0]
		merged := false
		for i := 1; i < len(ranges); i++ {
			if r.Overlap(ranges[i]) {
				r = r.Merge(ranges[i])
				merged = true
			} else {
				remaining = append(remaining, ranges[i])
			}
		}
		if !merged {
			out = append(out, r)
		} else {
			remaining = append(remaining, r)
		}
		ranges = remaining
	}

	return out
}
