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

	matrix := bytes.Split(fd, []byte("\n"))

	return matrix[:len(matrix)-1]
}

func isSquareRotated(left, right, topLeft, topRight int, matrix [][]byte) bool {
	sideH := right - left
	sideV := topRight - topLeft

	if sideV == 0 {
		return isSquare(left, right, topLeft, matrix)
	}

	if topLeft+sideH >= len(matrix) || topRight+sideH >= len(matrix) {
		return false
	}

	if left-sideV < 0 {
		return false
	}

	if matrix[topLeft+sideH][left-sideV] != VERTEX || matrix[topRight+sideH][right-sideV] != VERTEX {
		return false
	}

	return true
}

func isSquare(left, right, top int, matrix [][]byte) bool {
	sideH := right - left

	if top+sideH >= len(matrix) {
		return false
	}

	if matrix[top+sideH][left] != VERTEX || matrix[top+sideH][right] != VERTEX {
		return false
	}

	return true
}

func countSquares(matrix [][]byte) int {
	squares := 0

	for top := 0; top < len(matrix)-1; top++ {
		for left := 0; left < len(matrix[top])-1; left++ {
			if matrix[top][left] == VERTEX {
				for topRight := top; topRight < len(matrix); topRight++ {
					for right := left + 1; right < len(matrix[topRight]); right++ {
						if matrix[topRight][right] == VERTEX && isSquareRotated(left, right, top, topRight, matrix) {
							squares++
						}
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
