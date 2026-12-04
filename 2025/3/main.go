package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
)

var test bool

func init() {
	flag.BoolVar(&test, "test", false, "read test file")
}

func max(start, end int, bank string) int {
	max := start
	for i := start; i < end; i++ {
		if int(bank[i]-'0') > int(bank[max]-'0') {
			max = i
		}
	}
	return max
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

		// part1
		first := max(0, len(line)-1, line)
		second := max(first+1, len(line), line)

		num, _ := strconv.Atoi(string(line[first]) + string(line[second]))
		fmt.Println(num)
		part1 += num

		// part2
		b := ""
		n := -1
		for i := 0; i < 12; i++ {
			d := max(n+1, len(line)-(12-i-1), line)
			b += string(line[d])
			n = d
		}
		num, _ = strconv.Atoi(b)
		fmt.Println(b)
		part2 += num
	}

	fmt.Println(part1)
	fmt.Println(part2)
}
