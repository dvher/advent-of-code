package main

import (
	"bufio"
	"log"
	"maps"
	"math"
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

var adj *AdjacencyList

func main() {
	adj = &AdjacencyList{
		AdjList: make(map[string]*Set),
	}

	readFile("input.txt")
}

func computeCoordinates(knownCoords map[string]*Point) map[string]*Point {
	V := len(adj.AdjList)
	A := len(knownCoords)
	coords := make(map[string]*Point)

	maps.Copy(coords, knownCoords)

	vertices := []string{}
	anchors := []string{}

	for v := range adj.AdjList {
		vertices = append(vertices, v)
	}

	for v := range knownCoords {
		anchors = append(anchors, v)
	}

	ratios := []float64{}

	for i, u := range anchors[:A-1] {
		dist := make(map[string]int, V)
		dist[u] = 0
		q := new(Queue)
		q.Enqueue(u)

		for !q.Empty() {
			curr := q.Dequeue()
			for n := range adj.AdjList[curr].Storage {
				if _, ok := dist[n]; !ok {
					dist[n] = dist[curr] + 1
					q.Enqueue(n)
				}
			}
		}

		for j := i + 1; j < A-1; j++ {
			v := anchors[j]

			if d, ok := dist[v]; ok && d > 0 {
				dx := knownCoords[u].x - knownCoords[v].x
				dy := knownCoords[u].y - knownCoords[v].y
				distance := math.Sqrt(float64(dx*dx + dy*dy))
				ratios = append(ratios, distance/float64(dist[v]))
			}
		}
	}

	avg := getMean(ratios)
	T := float64(0)

	if len(ratios) > 0 {
		T = 2 * avg
	} else {
		T = 2
	}

	return nil
}

func getMean(ratios []float64) float64 {
	sum := float64(0)
	for _, ratio := range ratios {
		sum += ratio
	}

	return sum / float64(len(ratios))
}

func readFile(filepath string) {
	fd, err := os.Open(filepath)

	if err != nil {
		log.Fatalln(err)
	}

	scanner := bufio.NewScanner(fd)

	for scanner.Scan() {
		line := scanner.Text()

		org, destRaw, _ := strings.Cut(line, "-")

		destArr := strings.SplitSeq(destRaw, ",")

		for dst := range destArr {
			adj.Add(org, dst)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln(err)
	}
}

func (a *AdjacencyList) Add(org, dst string) {
	if _, ok := a.AdjList[org]; !ok {
		a.AdjList[org] = &Set{
			Storage: make(map[string]struct{}),
		}
	}

	a.AdjList[org].Add(dst)

	if _, ok := a.AdjList[dst]; !ok {
		a.AdjList[dst] = &Set{
			Storage: make(map[string]struct{}),
		}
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
	if _, ok := s.Storage[value]; !ok {
		return false
	}

	return true
}

func (s *Set) Len() int {
	return len(s.Storage)
}

func (q *Queue) Enqueue(value string) {
	q.Storage = append(q.Storage, value)
}

func (q *Queue) Dequeue() string {
	if len(q.Storage) <= 0 {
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
