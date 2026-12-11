package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
	"strconv"
)

type Template struct {
	Name string
	Re   *regexp.Regexp
}

var templates = []Template{
	{"seed", regexp.MustCompile(`^Seed: (?P<seed>\w+)$`)},
	{"start", regexp.MustCompile(`^Password start: (?P<start>\d+)$`)},
	{"length", regexp.MustCompile(`^Password length: (?P<length>\d+)$`)},
}

var (
	seed   string = ""
	start  int64  = 0
	length int64  = 0
)

func main() {
	readInput("input.txt")

	fmt.Println("Pass is", getSolution())
}

func getStep(x int64) int64 {
	m := 8*x + 1
	s := int64(math.Sqrt(float64(m)))
	for s*s > m {
		s--
	}
	for (s+1)*(s+1) <= m {
		s++
	}
	return (s-1)/2 + 1
}

func letterAt(p int64) byte {
	l := int64(len(seed))
	for p > l {
		n := getStep(p - l - 1)
		j := p - (l + n*(n-1)/2)
		p = 2*n - j
	}
	return seed[p-1]
}

func getSolution() string {
	res := make([]byte, 0, length)
	for p := start; p < start+length; p++ {
		res = append(res, letterAt(p))
	}
	return string(res)
}

func parseLine(s string, t Template) (string, error) {
	match := t.Re.FindStringSubmatch(s)

	if match == nil {
		return "", errors.New(fmt.Sprint("Couldn't find match for", t.Name))
	}

	for i, key := range t.Re.SubexpNames() {
		if key == "" {
			continue
		}
		return match[i], nil
	}

	return "", errors.New(fmt.Sprint("No matched found for", t.Name))
}

func readInput(filepath string) {
	fd, err := os.Open(filepath)

	if err != nil {
		log.Fatalln(err)
	}

	vars := []string{}

	scanner := bufio.NewScanner(fd)

	i := 0
	for scanner.Scan() {
		line := scanner.Text()

		res, err := parseLine(line, templates[i])

		if err != nil {
			log.Fatalln(err)
		}

		i++
		vars = append(vars, res)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln(err)
	}

	if len(vars) != 3 {
		log.Fatalln("Unexpected number of lines")
	}

	seed = vars[0]
	start, err = strconv.ParseInt(vars[1], 10, 64)

	if err != nil {
		log.Fatalln(err)
	}

	start += 100_000_000_000_000

	length, err = strconv.ParseInt(vars[2], 10, 64)

	if err != nil {
		log.Fatalln(err)
	}
}
