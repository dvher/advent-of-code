package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

var WAYPOINTS = []byte("roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv")

func readFile(filepath string) []byte {
	fd, err := os.ReadFile(filepath)

	if err != nil {
		log.Fatalln("File input not found")
	}

	return bytes.Trim(fd, "\n\r")
}

func searchWaypoint(color byte, index int) int {
	for i := (index + 1) % len(WAYPOINTS); true; i = (i + 1) % len(WAYPOINTS) {
		if WAYPOINTS[i] == color {
			return i
		}
	}

	return -1
}

func calcSteps(src, dst int) int {
	if src >= dst {
		return dst + len(WAYPOINTS) - src
	}

	return dst - src
}

func rearrangeInstructions(instructions []byte, startIdx int) ([]byte, int) {
	instructionsMap := make(map[byte]int)

	newInstructions := make([]byte, len(instructions))

	curIdx := startIdx

	for _, instruction := range instructions {
		if _, ok := instructionsMap[instruction]; !ok {
			instructionsMap[instruction] = 0
		}

		instructionsMap[instruction]++
	}

	totalSteps := 0

	for i := range instructions {
		var maxInst byte
		maxSteps := 0
		maxInstIdx := 0

		for inst := range instructionsMap {
			newIdx := searchWaypoint(inst, curIdx)
			steps := calcSteps(curIdx, newIdx)

			if steps > maxSteps {
				maxSteps = steps
				maxInst = inst
				maxInstIdx = newIdx
			}
		}

		totalSteps += maxSteps
		curIdx = maxInstIdx
		instructionsMap[maxInst]--

		if instructionsMap[maxInst] == 0 {
			delete(instructionsMap, maxInst)
		}

		newInstructions[i] = maxInst
	}

	return newInstructions, totalSteps

}

func main() {
	contents := readFile("input.txt")

	lastIdx := searchWaypoint(byte('r'), 0)

	newInstructions, steps := rearrangeInstructions(contents, lastIdx)

	fmt.Println("Longest road by instructions:", string(newInstructions))
	fmt.Println("Longest number of steps:", steps)

}
