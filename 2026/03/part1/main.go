package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

const VERTEX = byte('#')

func readFile(filepath string) [][]byte {
	fd, err := os.ReadFile(filepath)

	if err != nil {
		log.Panicln("File not found")
	}

	return bytes.Split(fd, []byte("\n"))
}

func isSquare(left, right, top int, matrix [][]byte) bool {
	side := right - left

	if top+side >= len(matrix)-1 {
		return false
	}

	if matrix[top+side][left] != VERTEX || matrix[top+side][right] != VERTEX {
		return false
	}

	return true
}

func countSquares(matrix [][]byte) int {
	squares := 0

	for row := 0; row < len(matrix)-2; row++ {
		for left := 0; left < len(matrix[row])-1; left++ {
			if matrix[row][left] == VERTEX {
				for right := left + 1; right < len(matrix[row]); right++ {
					if matrix[row][right] == VERTEX && isSquare(left, right, row, matrix) {
						squares++
					}
				}
			}
		}
	}

	return squares
}

func main() {
	matrix := readFile("input.txt")

	fmt.Println("Found", countSquares(matrix), "squares")
}
