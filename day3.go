//go:build day3

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func countSquares(input string) (int, error) {
	rawLines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	var grid []string
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			grid = append(grid, trimmed)
		}
	}

	if len(grid) == 0 {
		return 0, fmt.Errorf("empty input")
	}

	rows := len(grid)
	cols := len(grid[0])
	treeCols := make([][]int, rows)

	for r, row := range grid {
		if len(row) != cols {
			return 0, fmt.Errorf("non-rectangular grid at row %d: expected %d columns, got %d", r, cols, len(row))
		}
		for c := 0; c < cols; c++ {
			switch row[c] {
			case '#':
				treeCols[r] = append(treeCols[r], c)
			case '.':
			default:
				return 0, fmt.Errorf("unexpected character %q at (%d, %d)", row[c], r, c)
			}
		}
	}

	count := 0
	for r := 0; r < rows; r++ {
		rowTrees := treeCols[r]
		for i := 0; i < len(rowTrees); i++ {
			c1 := rowTrees[i]
			for j := i + 1; j < len(rowTrees); j++ {
				c2 := rowTrees[j]
				d := c2 - c1
				if r+d < rows && grid[r+d][c1] == '#' && grid[r+d][c2] == '#' {
					count++
				}
			}
		}
	}

	return count, nil
}

func readInput() (string, error) {
	if len(os.Args) > 1 {
		data, err := os.ReadFile(os.Args[1])
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(data)), nil
	}

	if data, err := os.ReadFile("input.txt"); err == nil {
		return strings.TrimSpace(string(data)), nil
	}

	reader := bufio.NewReader(os.Stdin)
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func main() {
	raw, err := readInput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	count, err := countSquares(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error counting squares: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(count)
}
