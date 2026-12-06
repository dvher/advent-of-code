package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func readFile(filepath string) []string {
	fd, err := os.ReadFile(filepath)

	if err != nil {
		log.Fatalln(err)
	}

	contents := strings.Trim(string(fd), "\r\n")

	operations := strings.Split(contents, " ")

	for i := range operations {
		operations[i] = strings.Trim(operations[i], "[]")
	}

	return operations
}

func recognizeOperation(op string) Operation {

	if len(op) == 0 {
		return nil
	}

	if op == "oct" {
		return Oct()
	}

	if op == "bksp" {
		return Backspace()
	}

	if op[0] == '*' {
		val, err := strconv.ParseInt(op[1:], 10, 64)

		if err != nil {
			log.Fatalln(err)
		}

		return Multiplicate(val)
	}

	if op[0] == '/' {
		val, err := strconv.ParseInt(op[1:], 10, 64)

		if err != nil {
			log.Fatalln(err)
		}

		return Divide(val)
	}

	val1Str, val2Str, found := strings.Cut(op, "->")

	if found {

		val1, err := strconv.ParseInt(val1Str, 10, 64)

		if err != nil {
			log.Fatalln(err)
		}

		val2, err := strconv.ParseInt(val2Str, 10, 64)

		if err != nil {
			log.Fatalln(err)
		}

		return Replace(val1, val2)
	}

	val, err := strconv.ParseInt(op, 10, 64)

	if err != nil {
		log.Fatalln(err)
	}

	return Append(val)
}

func getOperations(ops []string) []Operation {
	operations := make([]Operation, len(ops))

	for i, operation := range ops {
		operations[i] = recognizeOperation(operation)
	}

	return operations
}

func getAllCombinations(operations []Operation) map[int64]struct{} {
	const limit = 9999
	set := make(map[int64]struct{})
	values := []int64{0}

	for len(values) > 0 {
		next := []int64{}

		for _, v := range values {
			for _, op := range operations {
				newVal := op(v)

				if newVal > limit || newVal < -limit {
					continue
				}

				if _, seen := set[newVal]; seen {
					continue
				}

				set[newVal] = struct{}{}
				next = append(next, newVal)
			}
		}
		values = next
	}
	return set
}

func main() {
	contents := readFile("input.txt")
	operations := getOperations(contents)
	combs := getAllCombinations(operations)

	var sum int64 = 0
	for result := range combs {
		sum += result
	}

	fmt.Println("The sum of all possible results is", sum)
}

type Operation func(int64) int64

func Oct() Operation {
	return func(value int64) int64 {
		newVal, err := strconv.ParseInt(strconv.FormatInt(value, 8), 10, 64)

		if err != nil {
			log.Fatalln(err)
		}

		return newVal
	}
}

func Backspace() Operation {
	return func(value int64) int64 {
		return value / 10
	}
}

func Append(appendedVal int64) Operation {
	return func(value int64) int64 {
		return value*10 + appendedVal
	}
}

func Multiplicate(multVal int64) Operation {
	return func(value int64) int64 {
		return value * multVal
	}
}

func Divide(dividend int64) Operation {
	return func(value int64) int64 {
		return value / dividend
	}
}

func Replace(from, to int64) Operation {
	fromStr := strconv.FormatInt(from, 10)
	toStr := strconv.FormatInt(to, 10)
	return func(value int64) int64 {
		valueStr := strconv.FormatInt(value, 10)
		valueStr = strings.ReplaceAll(valueStr, fromStr, toStr)
		newVal, err := strconv.ParseInt(valueStr, 10, 64)

		if err != nil {
			log.Fatalln(err)
		}

		return newVal
	}
}
