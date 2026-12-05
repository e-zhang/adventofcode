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
	buttons := []Button{}
	for scanner.Scan() {
		line := scanner.Text()

		tokens := strings.Split(line, " ")
		for _, t := range tokens {
			buttons = append(buttons, parse(t))
			fmt.Println(buttons[len(buttons)-1].String())
		}
	}

	fmt.Println(do(buttons, 3))
	fmt.Println(do(buttons, 0))
}

func do(buttons []Button, max int) int {
	seen := map[int]struct{}{}
	push(0, buttons, 0, seen, max)

	sum := 0
	for k := range seen {
		sum += k
	}
	return sum
}

func push(value int, buttons []Button, depth int, seen map[int]struct{}, max int) {
	if max > 0 && depth > max {
		return
	}

	if _, ok := seen[value]; max == 0 && ok {
		return
	}

	seen[value] = struct{}{}

	for _, b := range buttons {
		x := b.Press(value)

		if max == 0 && x > 9999 {
			x = value
		}

		push(x, buttons, depth+1, seen, max)
	}
}

type Button interface {
	Press(value int) int
	String() string
}

type Digit struct {
	value int
}

func (d Digit) Press(value int) int {
	return value*10 + d.value
}

func (d Digit) String() string {
	return fmt.Sprintf("[%d]", d.value)
}

type Mult struct {
	value int
}

func (m Mult) Press(value int) int {
	return value * m.value
}
func (m Mult) String() string {
	return fmt.Sprintf("[*%d]", m.value)
}

type Div struct {
	value int
}

func (d Div) Press(value int) int {
	return value / d.value
}
func (d Div) String() string {
	return fmt.Sprintf("[/%d]", d.value)
}

type Replace struct {
	from int
	to   int
}

func (r Replace) Press(value int) int {
	if value == r.from {
		return r.to
	}

	next := 0
	factor := 1

	for value > 0 {
		d := value % 10
		if d == r.from {
			d = r.to
		}
		next += d * factor
		factor *= 10
		value /= 10
	}

	return next
}
func (r Replace) String() string {
	return fmt.Sprintf("[%d->%d]", r.from, r.to)
}

type Oct struct{}

func (o Oct) Press(value int) int {
	next := 0
	for value >= 8 {
		d, v := largestMultipleOct(value)
		next += d
		value -= v
	}

	next += value

	return next
}

func largestMultipleOct(v int) (int, int) {
	multiple := 1
	dec := 1
	for ; multiple*8 <= v; multiple *= 8 {
		dec *= 10
	}

	// fmt.Println(v, multiple)

	n := 0
	i := 0
	for ; n+multiple <= v; n += multiple {
		i += dec
	}

	return i, n
}

func (o Oct) String() string {
	return "[oct]"
}

type Bksp struct{}

func (b Bksp) Press(value int) int {
	return value / 10
}
func (b Bksp) String() string {
	return "[bksp]"
}

func parse(token string) Button {
	if token[0] != '[' && token[len(token)-1] != ']' {
		panic(token)
	}

	token = token[1 : len(token)-1]
	switch {
	case token == "oct":
		return Oct{}
	case token == "bksp":
		return Bksp{}
	case token[0] == '*':
		v, err := strconv.Atoi(token[1:])
		if err != nil {
			panic(err)
		}
		return Mult{v}
	case token[0] == '/':
		v, err := strconv.Atoi(token[1:])
		if err != nil {
			panic(err)
		}
		return Div{v}
	case strings.Index(token, "->") > 0:
		idx := strings.Index(token, "->")
		from, err := strconv.Atoi(token[:idx])
		if err != nil {
			panic(err)
		}
		to, err := strconv.Atoi(token[idx+2:])
		if err != nil {
			panic(err)
		}
		return Replace{from, to}
	default:
		v, err := strconv.Atoi(token)
		if err != nil {
			panic(err)
		}
		return Digit{v}
	}
}
