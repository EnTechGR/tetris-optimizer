// main.go
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"tetris-optimizer/tools"
	"time"
)

func main() {
	// Define the -v flag for verbose output
	verbose := flag.Bool("v", false, "Enable verbose output")
	flag.Parse() // Parse the flags

	// Check that exactly one argument (the file path) is provided
	if len(flag.Args()) != 1 {
		fmt.Println("ERROR: Incorrect number of arguments.")
		return
	}

	// Get the file path from the first argument
	filePath := flag.Args()[0]

	// Read the tetrominoes from the provided file
	tetrominoes, err := tools.ReadTetrominoes(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("ERROR: File does not exist", err)
		} else {
			// fmt.Println("ERROR: Failed to read tetrominoes", err)
			fmt.Println("ERROR")
		}
		return
	}

	// Only print verbose information if the -v flag is provided
	if *verbose {
		fmt.Println("\n🔍 Started solving...")
	}

	// Record the time before solving
	timeStarted := time.Now()

	// Solve the problem
	solution := tools.Solve(tetrominoes)
	if solution == nil {
		fmt.Println("ERROR: No solution found")
		return
	}

	// If verbose flag is provided, show the time taken and solution details
	if *verbose {
		fmt.Println("\n⌛ Time took to solve: ", time.Since(timeStarted))
		fmt.Println("\n📝 Result:\n")
	}

	// Print the solved board
	tools.PrintBoard(solution)
}
