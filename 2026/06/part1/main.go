package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
)

type AdjacencyList struct {
	AdjList map[string]*Set
}

type Set struct {
	Storage map[string]struct{}
}

type Queue struct {
	Storage []string
}

var adj *AdjacencyList

func main() {
	adj = &AdjacencyList{
		AdjList: make(map[string]*Set),
	}

	readFile("input.txt")

	fmt.Println("Center of the graph is", findGraphCenter())
}

// Based on https://cs.stackexchange.com/questions/119854/algorithm-for-finding-mean-center-of-unweighted-graph
func findGraphCenter() []string {
	V := adj.Len()
	eccentricity := make(map[string]int, V)
	radius := math.MaxInt

	for vertex := range adj.AdjList {
		dist := make(map[string]int, V)

		q := &Queue{}

		dist[vertex] = 0
		maxDist := 0
		q.Enqueue(vertex)

		for !q.Empty() {
			curr := q.Dequeue()
			maxDist = max(maxDist, dist[curr])

			for n := range adj.AdjList[curr].Storage {
				if _, ok := dist[n]; !ok {
					dist[n] = dist[curr] + 1
					q.Enqueue(n)
				}
			}
		}

		if len(dist) < V {
			log.Fatalln("No existe centro en grafo")
		}

		eccentricity[vertex] = maxDist
		radius = min(radius, maxDist)
	}

	center := []string{}

	for vertex := range adj.AdjList {
		if eccentricity[vertex] == radius {
			center = append(center, vertex)
		}
	}

	return center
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
