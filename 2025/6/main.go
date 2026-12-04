package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

var test bool

func init() {
	flag.BoolVar(&test, "test", false, "read test file")
}

type Problem struct {
	values    []int
	part2Vals []int
	op        string
}

func (p *Problem) AddValuesPart2(s string) {
	if len(s) > len(p.part2Vals) {
		p.part2Vals = append(p.part2Vals, make([]int, len(s)-len(p.part2Vals))...)
	}

	for i, c := range s {
		if c == ' ' {
			continue
		}
		v := int(c - '0')
		p.part2Vals[i] = p.part2Vals[i]*10 + v
	}
}

func (p Problem) SolvePart2() int {
	switch p.op {
	case "+":
		sum := 0
		for _, v := range p.part2Vals {
			sum += v
		}
		return sum
	case "*":
		product := 1
		for _, v := range p.part2Vals {
			product *= v
		}
		return product
	}

	log.Fatal("unknown op: " + p.op)
	return -1
}

func (p Problem) Solve() int {
	switch p.op {
	case "+":
		sum := 0
		for _, v := range p.values {
			sum += v
		}
		return sum
	case "*":
		product := 1
		for _, v := range p.values {
			product *= v
		}
		return product
	}

	log.Fatal("unknown op: " + p.op)
	return -1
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
	var problems []Problem
	var lines []string
	var ops string
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)

		tokens := strings.Split(line, " ")
		tokens = slices.DeleteFunc(tokens, func(s string) bool { return s == "" })

		if len(problems) < len(tokens) {
			problems = make([]Problem, len(tokens))
		}

		for i, t := range tokens {
			v, err := strconv.Atoi(t)
			if err != nil {
				problems[i].op = t
				ops = line
			} else {
				problems[i].values = append(problems[i].values, v)
			}
		}
	}
	lines = lines[:len(lines)-1]

	cols := []int{}
	start := 0
	for i, c := range ops {
		if i != 0 && c != ' ' {
			cols = append(cols, i-start-1)
			start = i
		}
	}
	cols = append(cols, len(ops)-start)
	for _, l := range lines {
		start := 0
		for i, c := range cols {
			s := l[start : start+c]
			start += c + 1
			fmt.Println(s)
			problems[i].AddValuesPart2(s)
		}
	}

	part1 := 0
	part2 := 0
	for _, p := range problems {
		s := p.Solve()
		fmt.Println(p)
		fmt.Println(s)
		part1 += s

		s = p.SolvePart2()
		fmt.Println(s)
		part2 += s
	}
	fmt.Println(part1)
	fmt.Println(part2)
}
