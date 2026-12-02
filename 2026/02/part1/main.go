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

func main() {
	contents := readFile("input.txt")

	lastIdx := searchWaypoint(byte('r'), 0)
	steps := 0

	for _, instruction := range contents {
		newIdx := searchWaypoint(instruction, lastIdx)

		if lastIdx >= newIdx {
			steps += newIdx + len(WAYPOINTS) - lastIdx
		} else {
			steps += newIdx - lastIdx
		}

		lastIdx = newIdx
	}

	fmt.Println(steps)

}
