package tools

// Solve solves the tetromino puzzle by backtracking
func Solve(tetrominoes []Tetromino) Board {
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

// initialBoardSize calculates the initial board size based on the number of tetrominoes
func initialBoardSize(numTetrominoes int) int {
	// Each tetromino has 4 squares, so we need at least sqrt(4 * n) size
	size := 2
	for size*size < numTetrominoes*4 {
		size++
	}
	return size
}

// backtrack performs backtracking to solve the puzzle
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
