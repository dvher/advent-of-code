package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
)

const ITERATIONS = 100

type AdjacencyList struct {
	AdjList map[string]*Set
}

type Set struct {
	Storage map[string]struct{}
}

type Queue struct {
	Storage []string
}

type Point struct {
	x int
	y int
}

type Arc struct {
	from string
	to   string
}

type Domains map[string]map[Point]struct{}

var adj *AdjacencyList

func main() {
	adj = &AdjacencyList{
		AdjList: make(map[string]*Set),
	}

	readFile("input.txt")
	known := map[string]Point{
		"1": {x: 47, y: 30},
		"2": {x: 29, y: 59},
		"3": {x: 56, y: 35},
	}

	fmt.Println(inferCoords(known, "2026"))
}

func inferCoords(known map[string]Point, n string) (Point, error) {
	if c, ok := known[n]; ok {
		return c, nil
	}
	if _, ok := adj.AdjList[n]; !ok {
		return Point{}, errors.New("node not in graph")
	}

	dist := make(map[string]map[string]int)
	for a := range known {
		dist[a] = bfsDistances(a)
	}
	if _, ok := dist[firstKey(known)][n]; !ok {
		return Point{}, errors.New("node not reachable from the known nodes")
	}

	dom := initDomains(known, dist)

	if err := propagate(dom); err != nil {
		return Point{}, err
	}

	if len(dom[n]) == 1 {
		return onlyPoint(dom[n]), nil
	}
	return Point{}, fmt.Errorf("not determined: %d candidates left", len(dom[n]))
}

func bfsDistances(start string) map[string]int {
	dist := map[string]int{start: 0}
	q := &Queue{}
	q.Enqueue(start)

	for !q.Empty() {
		v := q.Dequeue()
		for u := range adj.AdjList[v].Storage {
			if _, seen := dist[u]; !seen {
				dist[u] = dist[v] + 1
				q.Enqueue(u)
			}
		}
	}
	return dist
}

func initDomains(known map[string]Point, dist map[string]map[string]int) Domains {
	dom := make(Domains)
	anchorCells := make(map[Point]struct{})
	for _, c := range known {
		anchorCells[c] = struct{}{}
	}

	for v := range adj.AdjList {
		if c, ok := known[v]; ok {
			dom[v] = map[Point]struct{}{c: {}}
			continue
		}

		closest := ""
		for a := range known {
			if _, ok := dist[a][v]; !ok {
				continue
			}
			if closest == "" || dist[a][v] < dist[closest][v] {
				closest = a
			}
		}
		if closest == "" {
			continue
		}

		r := dist[closest][v]
		center := known[closest]
		cands := make(map[Point]struct{})

		for dx := -r; dx <= r; dx++ {
			rem := r - abs(dx)
			for dy := -rem; dy <= rem; dy++ {
				p := Point{x: center.x + dx, y: center.y + dy}
				if _, taken := anchorCells[p]; taken {
					continue
				}
				if fitsAllAnchors(p, v, known, dist) {
					cands[p] = struct{}{}
				}
			}
		}
		dom[v] = cands
	}
	return dom
}

func fitsAllAnchors(p Point, v string, known map[string]Point, dist map[string]map[string]int) bool {
	for a, c := range known {
		h := dist[a][v]
		m := manhattan(p, c)
		if m > h || (m-h)%2 != 0 {
			return false
		}
	}
	return true
}

func propagate(dom Domains) error {
	queue := []Arc{}
	for v := range dom {
		for u := range adj.AdjList[v].Storage {
			if u != v {
				if _, ok := dom[u]; ok {
					queue = append(queue, Arc{from: u, to: v})
				}
			}
		}
	}

	fixed := make(map[string]bool)
	for v := range dom {
		if len(dom[v]) == 1 {
			if err := claim(dom, v, fixed, &queue); err != nil {
				return err
			}
		}
	}

	for len(queue) > 0 {
		arc := queue[0]
		queue = queue[1:]

		if revise(dom, arc.from, arc.to) {
			if err := changed(dom, arc.from, fixed, &queue); err != nil {
				return err
			}
		}
	}
	return nil
}

func revise(dom Domains, x, y string) bool {
	removed := false
	for c := range dom[x] {
		supported := false
		for nb := range cardinalNeighbors(c) {
			if _, ok := dom[y][nb]; ok {
				supported = true
				break
			}
		}
		if !supported {
			delete(dom[x], c)
			removed = true
		}
	}
	return removed
}

func changed(dom Domains, x string, fixed map[string]bool, queue *[]Arc) error {
	if len(dom[x]) == 0 {
		return fmt.Errorf("contradiction at node %s", x)
	}
	for z := range adj.AdjList[x].Storage {
		if z != x {
			if _, ok := dom[z]; ok {
				*queue = append(*queue, Arc{from: z, to: x})
			}
		}
	}
	if len(dom[x]) == 1 {
		return claim(dom, x, fixed, queue)
	}
	return nil
}

func claim(dom Domains, x string, fixed map[string]bool, queue *[]Arc) error {
	pending := []string{x}

	for len(pending) > 0 {
		v := pending[len(pending)-1]
		pending = pending[:len(pending)-1]

		if fixed[v] {
			continue
		}
		if len(dom[v]) != 1 {
			return fmt.Errorf("contradiction at node %s", v)
		}
		fixed[v] = true
		cell := onlyPoint(dom[v])

		for w, cands := range dom {
			if w == v {
				continue
			}
			if _, ok := cands[cell]; !ok {
				continue
			}
			delete(cands, cell)
			if len(cands) == 0 {
				return fmt.Errorf("contradiction: %s and %s need the same cell", v, w)
			}
			for z := range adj.AdjList[w].Storage {
				if z != w {
					if _, ok := dom[z]; ok {
						*queue = append(*queue, Arc{from: z, to: w})
					}
				}
			}
			if len(cands) == 1 {
				pending = append(pending, w)
			}
		}
	}
	return nil
}

func cardinalNeighbors(p Point) map[Point]struct{} {
	return map[Point]struct{}{
		{x: p.x + 1, y: p.y}: {},
		{x: p.x - 1, y: p.y}: {},
		{x: p.x, y: p.y + 1}: {},
		{x: p.x, y: p.y - 1}: {},
	}
}

func manhattan(a, b Point) int {
	return abs(a.x-b.x) + abs(a.y-b.y)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func onlyPoint(s map[Point]struct{}) Point {
	for p := range s {
		return p
	}
	return Point{}
}

func firstKey(m map[string]Point) string {
	for k := range m {
		return k
	}
	return ""
}

func readFile(filepath string) {
	fd, err := os.Open(filepath)
	if err != nil {
		log.Fatalln(err)
	}
	defer fd.Close()

	scanner := bufio.NewScanner(fd)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		org, destRaw, _ := strings.Cut(line, "-")
		org = strings.TrimSpace(org)

		for dst := range strings.SplitSeq(destRaw, ",") {
			dst = strings.TrimSpace(dst)
			if dst != "" {
				adj.Add(org, dst)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln(err)
	}
}

func (a *AdjacencyList) Add(org, dst string) {
	if _, ok := a.AdjList[org]; !ok {
		a.AdjList[org] = &Set{Storage: make(map[string]struct{})}
	}
	a.AdjList[org].Add(dst)

	if _, ok := a.AdjList[dst]; !ok {
		a.AdjList[dst] = &Set{Storage: make(map[string]struct{})}
	}
	a.AdjList[dst].Add(org)
}

func (a *AdjacencyList) Len() int {
	return len(a.AdjList)
}

func (s *Set) Add(value string) {
	s.Storage[value] = struct{}{}
}

func (s *Set) In(value string) bool {
	_, ok := s.Storage[value]
	return ok
}

func (s *Set) Len() int {
	return len(s.Storage)
}

func (q *Queue) Enqueue(value string) {
	q.Storage = append(q.Storage, value)
}

func (q *Queue) Dequeue() string {
	if len(q.Storage) == 0 {
		log.Fatalln("Queue is empty")
	}
	val := q.Storage[0]
	q.Storage = q.Storage[1:]
	return val
}

func (q *Queue) Len() int {
	return len(q.Storage)
}

func (q *Queue) Empty() bool {
	return len(q.Storage) == 0
}
