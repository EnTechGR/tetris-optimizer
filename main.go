// main.go
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

type Point struct {
	x, y int
}

type Tetromino struct {
	points []Point
	letter rune
}

type Board [][]rune

// isConnected checks if all blocks in the tetromino are connected orthogonally
func isConnected(points []Point) bool {
	if len(points) != 4 {
		return false
	}

	// Create a visited map
	visited := make(map[Point]bool)
	visited[points[0]] = true

	// Count connected pieces starting from first point
	count := dfs(points[0], points, visited)

	// All 4 pieces should be connected
	return count == 4
}

// dfs performs depth-first search to count connected blocks
func dfs(current Point, points []Point, visited map[Point]bool) int {
	count := 1

	// Check all four directions (orthogonal neighbors)
	directions := []Point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

	for _, dir := range directions {
		next := Point{current.x + dir.x, current.y + dir.y}

		// Check if the neighbor point exists in our tetromino and hasn't been visited
		if containsPoint(points, next) && !visited[next] {
			visited[next] = true
			count += dfs(next, points, visited)
		}
	}

	return count
}

// containsPoint checks if a point exists in the slice of points
func containsPoint(points []Point, p Point) bool {
	for _, point := range points {
		if point == p {
			return true
		}
	}
	return false
}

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
	tetrominoes, err := readTetrominoes(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("ERROR: File does not exist", err)
		} else {
			fmt.Println("ERROR: Failed to read tetrominoes", err)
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
	solution := solve(tetrominoes)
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
	printBoard(solution)
}

func readTetrominoes(filename string) ([]Tetromino, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tetrominoes []Tetromino
	scanner := bufio.NewScanner(file)
	currentTetromino := make([]string, 0, 4)
	letter := 'A'

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			if len(currentTetromino) > 0 {
				tetromino, err := parseTetromino(currentTetromino, letter)
				if err != nil {
					return nil, err
				}
				tetrominoes = append(tetrominoes, tetromino)
				letter++
				currentTetromino = make([]string, 0, 4)
			}
			continue
		}

		if len(line) != 4 || !isValidLine(line) {
			return nil, fmt.Errorf("invalid tetromino format")
		}
		currentTetromino = append(currentTetromino, line)
	}

	// Handle last tetromino
	if len(currentTetromino) > 0 {
		tetromino, err := parseTetromino(currentTetromino, letter)
		if err != nil {
			return nil, err
		}
		tetrominoes = append(tetrominoes, tetromino)
	}

	if len(tetrominoes) == 0 {
		return nil, fmt.Errorf("no tetrominoes found")
	}

	return tetrominoes, nil
}

func isValidLine(line string) bool {
	for _, c := range line {
		if c != '.' && c != '#' {
			return false
		}
	}
	return true
}

func parseTetromino(lines []string, letter rune) (Tetromino, error) {
	// Check for exact 4 lines
	if len(lines) != 4 {
		return Tetromino{}, fmt.Errorf("invalid tetromino height")
	}

	// Check each line has exactly 4 characters
	for _, line := range lines {
		if len(line) != 4 {
			return Tetromino{}, fmt.Errorf("invalid tetromino width")
		}
	}

	var points []Point
	for y, line := range lines {
		for x, char := range line {
			if char == '#' {
				points = append(points, Point{x, y})
			} else if char != '.' {
				return Tetromino{}, fmt.Errorf("invalid character in tetromino")
			}
		}
	}

	// Check for exactly 4 blocks
	if len(points) != 4 {
		return Tetromino{}, fmt.Errorf("invalid number of blocks")
	}

	// Check if blocks are connected orthogonally
	if !isConnected(points) {
		return Tetromino{}, fmt.Errorf("blocks must be connected orthogonally")
	}

	// Normalize points to top-left corner
	minX, minY := points[0].x, points[0].y
	for _, p := range points {
		if p.x < minX {
			minX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
	}

	for i := range points {
		points[i].x -= minX
		points[i].y -= minY
	}

	return Tetromino{points: points, letter: letter}, nil
}

func solve(tetrominoes []Tetromino) Board {
	size := initialBoardSize(len(tetrominoes))
	for {
		board := make(Board, size)
		for i := range board {
			board[i] = make([]rune, size)
			for j := range board[i] {
				board[i][j] = '.'
			}
		}

		if backtrack(board, tetrominoes, 0) {
			return board
		}
		size++
	}
}

func initialBoardSize(numTetrominoes int) int {
	// Each tetromino has 4 squares, so we need at least sqrt(4 * n) size
	size := 2
	for size*size < numTetrominoes*4 {
		size++
	}
	return size
}

func backtrack(board Board, tetrominoes []Tetromino, index int) bool {
	if index == len(tetrominoes) {
		return true
	}

	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board); x++ {
			if canPlace(board, tetrominoes[index], x, y) {
				place(board, tetrominoes[index], x, y)
				if backtrack(board, tetrominoes, index+1) {
					return true
				}
				remove(board, tetrominoes[index], x, y)
			}
		}
	}
	return false
}

func canPlace(board Board, tetromino Tetromino, x, y int) bool {
	for _, p := range tetromino.points {
		newX, newY := x+p.x, y+p.y
		if newX < 0 || newY < 0 || newX >= len(board) || newY >= len(board) {
			return false
		}
		if board[newY][newX] != '.' {
			return false
		}
	}
	return true
}

func place(board Board, tetromino Tetromino, x, y int) {
	for _, p := range tetromino.points {
		board[y+p.y][x+p.x] = tetromino.letter
	}
}

func remove(board Board, tetromino Tetromino, x, y int) {
	for _, p := range tetromino.points {
		board[y+p.y][x+p.x] = '.'
	}
}

func printBoard(board Board) {
	for _, row := range board {
		fmt.Println(string(row))
	}
}
