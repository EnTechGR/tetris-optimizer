package tools

// isValidLine checks if a line of tetromino data is valid
func isValidLine(line string) bool {
	for _, c := range line {
		if c != '.' && c != '#' {
			return false
		}
	}
	return true
}
