package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	f, err := os.Open("input")
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(f)
	start := 50
	part1 := 0
	part2 := 0
	for scanner.Scan() {
		line := scanner.Text()

		fmt.Println(line)
		dir := line[0:1]
		num, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Fatal(err)
		}

		next := -1
		switch dir {
		case "R":
			next = (start + num)
			// count every rotation
			for next >= 100 {
				next -= 100
				part2++
			}
			// dont double count if we land on 0
			if next == 0 {
				part2--
			}

		case "L":
			next = (start - num)
			for next < 0 {
				next += 100
				part2++
			}
			// dont double count if we started on 0
			if start == 0 {
				part2--
			}
		}

		fmt.Println(next, start, part2)
		if next < 0 {
			log.Fatal(next)
		}

		if next == 0 {
			part1++
		}
		start = next
	}

	fmt.Println(part1)
	fmt.Println(part1 + part2)
}
