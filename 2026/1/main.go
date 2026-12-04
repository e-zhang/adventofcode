package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	f, err := os.Open("input")
	if err != nil {
		panic(err)
	}

	counts := map[int]int{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		val, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		if v, ok := counts[val]; ok {
			counts[val] = v + 1
		} else {
			counts[val] = 1
		}
	}

	ids := []int{}
	for k := range counts {
		ids = append(ids, k)
	}

	sort.SliceStable(ids, func(i, j int) bool {
		return counts[ids[i]] < counts[ids[j]]
	})

	fmt.Println(ids[len(ids)-1], ids[len(ids)-2], ids[len(ids)-3])
	fmt.Println(ids[len(ids)-1] * ids[len(ids)-2] * ids[len(ids)-3])

	fmt.Println(ids[0], ids[1], ids[2])
	fmt.Println(ids[0] * ids[1] * ids[2])
}
