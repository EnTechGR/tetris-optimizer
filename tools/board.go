package tools

import "fmt"

type Board [][]rune

// PrintBoard prints the board to the console
func PrintBoard(board Board) {
	for _, row := range board {
		fmt.Println(string(row))
	}
}
