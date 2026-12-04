package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

var test bool

func init() {
	flag.BoolVar(&test, "test", false, "read test file")
}

type Junction struct {
	x int
	y int
	z int
}

func (j Junction) Distance(o Junction) float64 {
	dx := o.x - j.x
	dy := o.y - j.y
	dz := o.z - j.z
	return math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
}

type Pair struct {
	a int
	b int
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
	junctions := []Junction{}
	for scanner.Scan() {
		line := scanner.Text()
		tokens := strings.Split(line, ",")

		x, _ := strconv.Atoi(tokens[0])
		y, _ := strconv.Atoi(tokens[1])
		z, _ := strconv.Atoi(tokens[2])

		junctions = append(junctions, Junction{x, y, z})
	}

	dist := [][]float64{}
	connections := [][]bool{}
	for i := 0; i < len(junctions); i++ {
		dist = append(dist, make([]float64, len(junctions)))
		connections = append(connections, make([]bool, len(junctions)))
	}

	for i, j1 := range junctions {
		for j, j2 := range junctions[i+1:] {
			dist[i][i+1+j] = j1.Distance(j2)
			fmt.Println(j1, j2, dist[i][i+1+j])
		}
	}

	seen := map[Pair]struct{}{}

	uf := MakeUnionFind(len(junctions))

	rounds := 0
	for {
		p := min(dist, seen)
		connections[p.a][p.b] = true
		connections[p.b][p.a] = true
		uf.Union(p.a, p.b)
		seen[p] = struct{}{}

		rounds++

		// circuits := countCircuits(connections, junctions)
		// fmt.Println(circuits)
		sets := uf.Sets()

		if (test && rounds == 10) || (!test && rounds == 1000) {
			// part1 := len(circuits[0]) * len(circuits[1]) * len(circuits[2])
			part1 := sets[0] * sets[1] * sets[2]
			fmt.Println(part1)
		}

		// if len(circuits) == 1 {
		if sets[0] == len(sets) {
			fmt.Println(p)
			part2 := junctions[p.a].x * junctions[p.b].x
			fmt.Println(part2)
			break
		}

		// fmt.Println(rounds, len(circuits))
	}

}

func countCircuits(connections [][]bool, junctions []Junction) []map[int]struct{} {
	circuits := []map[int]struct{}{}

	for i := range junctions {
		found := false
		for _, c := range circuits {
			if _, ok := c[i]; ok {
				found = true
				break
			}
		}

		if found {
			continue
		}

		// fmt.Println("========")
		q := []int{i}
		circuit := map[int]struct{}{i: struct{}{}}
		seen := map[Pair]struct{}{}

		for len(q) > 0 {
			x := q[0]
			q = q[1:]

			for j, ok := range connections[x] {
				if !ok {
					continue
				}

				if _, ok := seen[Pair{i, j}]; ok {
					continue
				}

				q = append(q, j)

				seen[Pair{i, j}] = struct{}{}
				seen[Pair{j, i}] = struct{}{}

				circuit[i] = struct{}{}
				circuit[j] = struct{}{}

				// fmt.Println(junctions[i], junctions[j])
			}
		}
		// fmt.Println(circuit)
		circuits = append(circuits, circuit)
		// fmt.Println("========")
	}

	slices.SortFunc(circuits, func(a, b map[int]struct{}) int { return len(b) - len(a) })
	return circuits
}

func min(d [][]float64, seen map[Pair]struct{}) Pair {
	m := -1.0
	p := Pair{-1, -1}
	for i, u := range d {
		for j, v := range u {
			if v == 0.0 {
				continue
			}
			if m < 0 || v < m {
				if _, ok := seen[Pair{i, j}]; ok {
					continue
				}

				m = v
				p = Pair{i, j}
			}
		}
	}

	return p
}

// Union Find

type UnionFind struct {
	parents []int
}

func MakeUnionFind(sz int) UnionFind {
	parents := make([]int, sz)
	for i := range parents {
		parents[i] = i
	}

	return UnionFind{parents}
}

func (u *UnionFind) Find(i int) int {
	if u.parents[i] == i {
		return i
	}

	return u.Find(u.parents[i])
}

func (u *UnionFind) Union(i, j int) {
	pi := u.Find(i)
	pj := u.Find(j)

	if pi == pj {
		return
	}

	u.parents[pi] = pj
}

func (u *UnionFind) Sets() []int {
	sets := make([]int, len(u.parents))

	for i := range u.parents {
		sets[u.Find(i)] += 1
	}

	slices.SortFunc(sets, func(a, b int) int { return b - a })
	return sets
}
