package tools

type Point struct {
	x, y int
}

type Tetromino struct {
	points []Point
	letter rune
}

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
