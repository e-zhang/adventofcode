package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

var file string

func init() {
	flag.StringVar(&file, "file", "input", "read test file")
}

func main() {
	flag.Parse()

	f, err := os.Open(file)
	if err != nil {
		panic(err)
	}

	colors := []string{"r", "o", "y", "g", "b", "v"}

	scanner := bufio.NewScanner(f)
	cost := 0
	costAlt := 0
	barcode := ""
	for scanner.Scan() {
		line := scanner.Text()
		c := check("", line, colors)
		c2 := check2(line)
		fmt.Println(line, c, c2)
		cost += c
		barcode += line

		costAlt += c2
	}

	fmt.Println(cost)
	fmt.Println(check2(barcode))
}

func check2(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		if matchingIndex(i, barcode) {
			return i
		}
	}
	return -1
}

func matchingIndex(i int, barcode string) bool {
	for j := 0; j < i; j++ {
		seen := '?'
		for idx := j; idx < len(barcode); idx += i {
			c := rune(barcode[idx])
			// fmt.Printf("i: %d, idx: %d, c: %s, seen: %s\n", i, idx, string(c), string(seen))
			if seen != '?' && seen != c && c != '?' {
				return false
			}
			seen = c
		}

	}
	return true
}

func check(segment string, barcode string, colors []string) int {
	q := []string{string(barcode[0])}
	if q[0] == "?" {
		q = make([]string, len(colors))
		copy(q, colors)
	}

	for len(q) > 0 {
		next := q[0]
		q = q[1:]

		if repeats(next, barcode) {
			return len(next)
		}

		if len(next) == len(barcode) {
			continue
		}

		if rune(barcode[len(next)]) != '?' {
			q = append(q, next+string(barcode[len(next)]))
		} else {
			for _, c := range colors {
				q = append(q, next+c)
			}
		}
	}

	return -1
}

func repeats(segment string, barcode string) bool {
	if len(segment) == 0 {
		return false
	}

	idx := 0
	for idx < len(barcode) {
		num := min(len(barcode)-idx, len(segment))

		if !matches(segment[:num], barcode[idx:idx+num]) {
			return false
		}

		idx += num
	}

	return true
}

func matches(x, y string) bool {
	for i, c := range x {
		if rune(y[i]) != '?' && rune(y[i]) != c && c != '?' {
			return false
		}
	}

	return true
}
