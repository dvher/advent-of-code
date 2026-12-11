package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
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

type Equation struct {
	Coef map[string]*big.Rat
	Rhs  *big.Rat
}

type System struct {
	Pivots map[string]Equation
}

var templates = []Template{
	{"at", regexp.MustCompile(`^(?P<name>\w+) is at (?P<x>-?\d+),(?P<y>-?\d+)$`)},
	{"from", regexp.MustCompile(`^(?P<name>\w+) is (?P<x>[+-]?\d+),(?P<y>[+-]?\d+) from (?P<ref>\w+)$`)},
	{"between", regexp.MustCompile(`^(?P<name>\w+) is between (?P<ref>\w+) and (?P<ref>\w+)$`)},
}

var words map[string]*Instruction

var instructions []*Instruction

var solvedCoords map[string]Point

func main() {
	words = make(map[string]*Instruction)
	solvedCoords = make(map[string]Point)
	readInput("input.txt")

	fmt.Println(solve("X"))
}

func solve(goal string) (Point, bool) {
	sysX := &System{Pivots: map[string]Equation{}}
	sysY := &System{Pivots: map[string]Equation{}}

	for _, inst := range instructions {
		eqX, eqY := toEquations(inst)
		sysX.Add(eqX)
		sysY.Add(eqY)
	}

	x, okX := sysX.Value(goal)
	y, okY := sysY.Value(goal)

	if !okX || !okY {
		return Point{}, false
	}

	return Point{X: x, Y: y}, true
}

func toEquations(inst *Instruction) (Equation, Equation) {
	name := inst.Fields["name"]

	switch inst.Kind {
	case "at":
		p := NewPoint(inst.Fields["x"], inst.Fields["y"])
		return NewEquation(p.X, name, 1), NewEquation(p.Y, name, 1)
	case "from":
		p := NewPoint(inst.Fields["x"], inst.Fields["y"])
		ref := inst.Refs[0]
		return NewEquation(p.X, name, 1, ref, -1), NewEquation(p.Y, name, 1, ref, -1)
	default:
		a, b := inst.Refs[0], inst.Refs[1]
		return NewEquation(0, name, 2, a, -1, b, -1), NewEquation(0, name, 2, a, -1, b, -1)
	}
}

func NewEquation(rhs int, terms ...any) Equation {
	e := Equation{Coef: map[string]*big.Rat{}, Rhs: big.NewRat(int64(rhs), 1)}

	for i := 0; i < len(terms); i += 2 {
		name := terms[i].(string)
		c := big.NewRat(int64(terms[i+1].(int)), 1)

		if old, ok := e.Coef[name]; ok {
			c.Add(c, old)
		}

		if c.Sign() == 0 {
			delete(e.Coef, name)
		} else {
			e.Coef[name] = c
		}
	}

	return e
}

func (e Equation) Subtract(factor *big.Rat, p Equation) {
	for name, c := range p.Coef {
		cur, ok := e.Coef[name]
		if !ok {
			cur = new(big.Rat)
			e.Coef[name] = cur
		}

		cur.Sub(cur, new(big.Rat).Mul(factor, c))

		if cur.Sign() == 0 {
			delete(e.Coef, name)
		}
	}

	e.Rhs.Sub(e.Rhs, new(big.Rat).Mul(factor, p.Rhs))
}

func (s *System) Add(e Equation) {
	for {
		pivot := ""
		for name := range e.Coef {
			if _, ok := s.Pivots[name]; ok {
				pivot = name
				break
			}
		}

		if pivot == "" {
			break
		}

		e.Subtract(new(big.Rat).Set(e.Coef[pivot]), s.Pivots[pivot])
	}

	if len(e.Coef) == 0 {
		if e.Rhs.Sign() != 0 {
			log.Fatalln("inconsistent instructions")
		}
		return
	}

	pivot := ""
	for name := range e.Coef {
		pivot = name
		break
	}

	inv := new(big.Rat).Inv(e.Coef[pivot])
	for _, c := range e.Coef {
		c.Mul(c, inv)
	}
	e.Rhs.Mul(e.Rhs, inv)

	for _, p := range s.Pivots {
		if c, ok := p.Coef[pivot]; ok {
			p.Subtract(new(big.Rat).Set(c), e)
		}
	}

	s.Pivots[pivot] = e
}

func (s *System) Value(name string) (int, bool) {
	p, ok := s.Pivots[name]

	if !ok || len(p.Coef) != 1 || !p.Rhs.IsInt() {
		return 0, false
	}

	return int(p.Rhs.Num().Int64()), true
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
		instructions = append(instructions, inst)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln(err)
	}

	return ""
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
