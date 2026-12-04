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
	idx := 0
	for scanner.Scan() {
		line := scanner.Text()

		tokens := strings.Split(line, " ")
		idx++

		var indicator string
		var buttons [][]int
		var joltage []int
		for _, t := range tokens {
			switch t[0] {
			case '[':
				indicator = t[1 : len(t)-1]
			case '(':
				vals := strings.Split(t[1:len(t)-1], ",")
				var b []int
				for _, v := range vals {
					n, _ := strconv.Atoi(v)
					b = append(b, n)
				}
				buttons = append(buttons, b)
			case '{':
				vals := strings.Split(t[1:len(t)-1], ",")
				for _, v := range vals {
					n, _ := strconv.Atoi(v)
					joltage = append(joltage, n)
				}
			}
		}

		fmt.Println(" ------ ")
		part1 += configure(indicator, buttons)
		fmt.Println("===== 2 ======")
		fmt.Println(joltage)
		ans := configure2(joltage, buttons)
		if ans < 0 {
			fmt.Println("FAILED", joltKey(joltage))
			break
		}
		part2 += ans
	}
	fmt.Println(part1)
	fmt.Println(part2)
}

func toString(x []bool) string {
	s := strings.Builder{}
	for _, b := range x {
		if b {
			s.WriteRune('#')
		} else {
			s.WriteRune('.')
		}
	}
	return s.String()
}

func configure(indicator string, buttons [][]int) int {
	state := map[string]int{}
	curr := make([]byte, len(indicator))
	for i := range indicator {
		curr[i] = '.'
	}

	doButtons(indicator, string(curr), buttons, nil, state, 0)
	return state[indicator]
}

func configure2(joltage []int, buttons [][]int) int {
	state := map[string]int{}

	return doJoltage(joltage, buttons, state)
}

func calculatePaths(joltage []int, buttons [][]int) [][][]int {
	state := map[string]int{}
	curr := make([]byte, len(joltage))
	for i := range joltage {
		curr[i] = '.'
	}

	parity := make([]bool, len(joltage))
	for i := range joltage {
		parity[i] = joltage[i]%2 == 1
	}

	paths := doButtons(toString(parity), string(curr), buttons, nil, state, 0)
	// always include a null path where no buttons are picked
	paths = append(paths, [][]int{})
	return paths
}

func merge(buttons [][]int, sz int) []int {
	out := make([]int, sz)
	for _, b := range buttons {
		for _, i := range b {
			out[i] += 1
		}
	}
	return out
}

func doJoltage(joltage []int, buttons [][]int, state map[string]int) int {
	done := true
	for _, j := range joltage {
		if j > 0 {
			done = false
			break
		}
	}

	if done {
		return 0
	}

	if n, ok := state[joltKey(joltage)]; ok {
		return n
	}

	paths := calculatePaths(joltage, buttons)
	min := -1
	for _, p := range paths {
		// assume we press this button combo once
		next := make([]int, len(joltage))
		c := merge(p, len(joltage))
		skip := false
		// check if remaining is even
		even := true
		for i := range next {
			next[i] = joltage[i] - c[i]
			if next[i] < 0 {
				skip = true
				break
			}
			if next[i]%2 == 1 {
				even = false
				break
			}
			next[i] = next[i] / 2
		}

		if skip || !even {
			continue
		}

		presses := 2 * doJoltage(next, buttons, state)
		if presses < 0 {
			continue
		}

		presses += len(p)
		if min < 0 || presses < min {
			min = presses
		}
	}

	state[joltKey(joltage)] = min
	return min
}

func doButtons(indicator, curr string, buttons, path [][]int, state map[string]int, step int) [][][]int {
	if curr == indicator && len(path) > 0 {
		if n, ok := state[curr]; ok {
			if step < n {
				state[curr] = step
			}
		} else {
			state[curr] = step
		}
		return [][][]int{path}
	}

	state[curr] = step

	paths := [][][]int{}
	for i, b := range buttons {
		next := []byte(curr)

		for _, j := range b {
			if curr[j] == '.' {
				next[j] = '#'
			} else {
				next[j] = '.'
			}
		}

		k := string(next)
		// only use buttons once
		q := make([][]int, len(path))
		copy(q, path)
		q = append(q, b)

		p := doButtons(indicator, k, buttons[i+1:], q, state, step+1)
		paths = append(paths, p...)
	}

	return paths
}

func joltKey(j []int) string {
	k := strings.Builder{}
	k.WriteString("{")
	for i, x := range j {
		if i > 0 {
			k.WriteString(",")
		}
		k.WriteString(fmt.Sprintf("%d", x))
	}
	k.WriteString("}")
	return k.String()
}
