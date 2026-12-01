package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func readInput(filepath string) string {
	fileByte, err := os.ReadFile(filepath)

	if err != nil {
		panic(err)
	}

	return string(fileByte)
}

func parseInput(contents string) []int {
	arr := strings.Split(contents, "\n")

	finalArr := []int{}

	for _, v := range arr {
		if len(v) < 1 {
			break
		}

		intValue, err := strconv.Atoi(v)

		if err != nil {
			panic(err)
		}

		finalArr = append(finalArr, intValue)
	}

	return finalArr
}

func main() {
	numbersCounter := make(map[int]int)

	numbers := parseInput(readInput("input.txt"))

	for _, v := range numbers {
		if _, ok := numbersCounter[v]; !ok {
			numbersCounter[v] = 0
		}
		numbersCounter[v]++
	}

	keys := make([]int, 0, len(numbersCounter))

	for key := range numbersCounter {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return numbersCounter[keys[i]] > numbersCounter[keys[j]]
	})

	multiplier := 1

	for i := 0; i < len(keys) && i < 3; i++ {
		multiplier *= keys[i]
	}

	fmt.Println(multiplier)

}
