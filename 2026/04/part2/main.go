package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func readFile(filepath string) *bufio.Scanner {
	fd, err := os.Open(filepath)

	if err != nil {
		log.Fatalln(err)
	}

	return bufio.NewScanner(fd)
}

func checkInstruction(length int, s string) bool {
	for ins := range length {
		seen := map[byte]struct{}{}
		seen[byte('?')] = struct{}{}
		for i := ins; i < len(s); i += length {
			if _, ok := seen[s[i]]; !ok {
				if len(seen) >= 2 {
					return false
				}

				seen[s[i]] = struct{}{}
			}
		}
	}

	return true
}

func getInstructions(s string) int {
	for i := 1; i <= len(s); i++ {
		if checkInstruction(i, s) {
			return i
		}
	}

	return -1
}

func main() {
	scanner := readFile("input3.txt")

	builder := strings.Builder{}

	for scanner.Scan() {
		builder.WriteString(scanner.Text())
	}

	fmt.Println("Instructions count is", getInstructions(builder.String()))
}
