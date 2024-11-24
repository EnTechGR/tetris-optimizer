package tools

import (
	"bufio"
	"fmt"
	"os"
)

// ReadTetrominoes reads tetromino data from a file
func ReadTetrominoes(filename string) ([]Tetromino, error) {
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

// isValidLine checks if a line of tetromino data is valid
func isValidLine(line string) bool {
	for _, c := range line {
		if c != '.' && c != '#' {
			return false
		}
	}
	return true
}

// parseTetromino parses tetrominoes into the internal structure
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
