package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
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
	scanner := readFile("input.txt")

	sum := 0

	for scanner.Scan() {
		val := getInstructions(scanner.Text())
		sum += val
	}

	fmt.Println("Sum of instructions is", sum)
}
