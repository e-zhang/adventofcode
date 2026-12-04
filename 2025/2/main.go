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
	part1 := 0
	part2 := 0
	for scanner.Scan() {
		line := scanner.Text()
		ranges := strings.Split(line, ",")
		for _, r := range ranges {
			x := strings.Split(r, "-")
			first, _ := strconv.Atoi(x[0])
			last, _ := strconv.Atoi(x[1])

			for i := first; i <= last; i++ {
				s := strconv.Itoa(i)
				mid := len(s) / 2
				if s[:mid] == s[mid:] {
					part1 += i
				}

				if calcPart2(s) {
					fmt.Println(i)
					part2 += i
				}
			}
		}
	}

	fmt.Println(part1)
	fmt.Println(part2)
}

func calcPart2(s string) bool {
loop:
	for i := 1; i <= len(s)/2; i++ {
		if len(s)%i != 0 {
			continue
		}

		seq := s[:i]
		for j := i; j < len(s); j += i {
			if seq != s[j:j+i] {
				continue loop
			}
		}

		return true
	}

	return false
}
