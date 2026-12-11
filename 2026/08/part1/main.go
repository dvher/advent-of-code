package main

import (
	"bufio"
	"errors"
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

var templates = []Template{
	{"seed", regexp.MustCompile(`^Seed: (?P<seed>\w+)$`)},
	{"start", regexp.MustCompile(`^Password start: (?P<start>\d+)$`)},
	{"length", regexp.MustCompile(`^Password length: (?P<length>\d+)$`)},
}

var (
	seed   string = ""
	start         = 0
	length        = 0
)

func main() {
	readInput("input.txt")

	fmt.Println("Pass is", findPass())
}

func findPass() string {
	step := 1
	pass := seed
	for len(pass) < start+length {
		newStr := ""
		for _, p := range pass[step-1 : 2*step-1] {
			newStr = string(p) + newStr
		}
		step++
		pass += newStr
	}

	return pass[start-1 : start+length-1]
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
	start, err = strconv.Atoi(vars[1])

	if err != nil {
		log.Fatalln(err)
	}

	length, err = strconv.Atoi(vars[2])

	if err != nil {
		log.Fatalln(err)
	}
}
