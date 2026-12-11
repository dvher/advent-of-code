package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
)

type Template struct {
	Name string
	Re   *regexp.Regexp
}

type Instruction struct {
	Kind   string
	Fields map[string]string
	Refs   []string
}

type Point struct {
	X int
	Y int
}

type Queue struct {
	Storage []string
}

var templates = []Template{
	{"at", regexp.MustCompile(`^(?P<name>\w+) is at (?P<x>-?\d+),(?P<y>-?\d+)$`)},
	{"from", regexp.MustCompile(`^(?P<name>\w+) is (?P<x>[+-]?\d+),(?P<y>[+-]?\d+) from (?P<ref>\w+)$`)},
	{"between", regexp.MustCompile(`^(?P<name>\w+) is between (?P<ref>\w+) and (?P<ref>\w+)$`)},
}

var words map[string]*Instruction

var solvedCoords map[string]Point

func main() {
	words = make(map[string]*Instruction)
	solvedCoords = make(map[string]Point)
	readInput("input.txt")

	refs := getRefs("SHOVEL")
	fillCoords(refs)

	fmt.Println(getCoords(words["SHOVEL"]))
}

func fillCoords(refs []string) {
	q := &Queue{}
	q.Storage = make([]string, len(refs))

	copy(q.Storage, refs)

	for !q.Empty() {
		curr := q.Dequeue()

		coords, found := getCoords(words[curr])

		if !found {
			q.Enqueue(curr)
			continue
		}

		solvedCoords[curr] = coords
	}
}

func getCoords(inst *Instruction) (Point, bool) {
	if inst.Kind == "at" {
		return NewPoint(inst.Fields["x"], inst.Fields["y"]), true
	}

	if inst.Kind == "from" {
		if c, ok := solvedCoords[inst.Refs[0]]; ok {
			return c.Move(NewPoint(inst.Fields["x"], inst.Fields["y"])), true
		}
	}

	if inst.Kind == "between" {
		if _, ok := solvedCoords[inst.Refs[0]]; !ok {
			return Point{}, false
		}

		if _, ok := solvedCoords[inst.Refs[1]]; !ok {
			return Point{}, false
		}

		return solvedCoords[inst.Refs[0]].Between(solvedCoords[inst.Refs[1]]), true
	}

	return Point{}, false
}

func getRefs(goal string) []string {
	refs := []string{}

	if _, ok := words[goal]; !ok {
		log.Fatalln(goal, "not in instructions")
	}

	q := &Queue{}
	q.Enqueue(goal)

	for !q.Empty() {
		next := q.Dequeue()

		instruction := words[next]

		for _, ref := range instruction.Refs {
			refs = append(refs, ref)
			q.Enqueue(ref)
		}

		if instruction.Kind == "at" {
			solvedCoords[next] = NewPoint(instruction.Fields["x"], instruction.Fields["y"])
		}
	}

	return refs
}

func parseLine(s string) *Instruction {
	for _, t := range templates {
		match := t.Re.FindStringSubmatch(s)

		if match == nil {
			continue
		}

		ins := &Instruction{Kind: t.Name, Fields: map[string]string{}}

		for i, key := range t.Re.SubexpNames() {
			switch key {
			case "":
			case "ref":
				ins.Refs = append(ins.Refs, match[i])
			default:
				ins.Fields[key] = match[i]
			}
		}

		return ins
	}

	return nil
}

func readInput(filepath string) string {
	fd, err := os.Open(filepath)

	if err != nil {
		log.Fatalln(err)
	}

	scanner := bufio.NewScanner(fd)

	for scanner.Scan() {
		line := scanner.Text()
		inst := parseLine(line)

		if inst == nil {
			log.Fatalln("Line", line, "doesn't fit templates")
		}

		words[inst.Fields["name"]] = inst
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln(err)
	}

	return ""
}

func (q *Queue) Enqueue(value string) {
	q.Storage = append(q.Storage, value)
}

func (q *Queue) Dequeue() string {
	value := q.Storage[0]
	q.Storage = q.Storage[1:]
	return value
}

func (q *Queue) Len() int {
	return len(q.Storage)
}

func (q *Queue) Empty() bool {
	return q.Len() == 0
}

func (p Point) Move(p2 Point) Point {
	newP := Point{
		X: p.X + p2.X,
		Y: p.Y + p2.Y,
	}

	return newP
}

func (p Point) Between(p2 Point) Point {
	return Point{
		X: (p.X + p2.X) / 2,
		Y: (p.Y + p2.Y) / 2,
	}
}

func NewPoint(x, y string) Point {
	intX, err := strconv.Atoi(x)

	if err != nil {
		log.Fatalln(err)
	}

	intY, err := strconv.Atoi(y)

	if err != nil {
		log.Fatalln(err)
	}

	return Point{X: intX, Y: intY}
}
