//go:build day3

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func parseGrid(input string) ([]string, error) {
	rawLines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	var grid []string
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			grid = append(grid, trimmed)
		}
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("empty input")
	}

	cols := len(grid[0])
	for r, row := range grid {
		if len(row) != cols {
			return nil, fmt.Errorf("non-rectangular grid at row %d: expected %d columns, got %d", r, cols, len(row))
		}
		for c := 0; c < cols; c++ {
			if row[c] != '#' && row[c] != '.' {
				return nil, fmt.Errorf("unexpected character %q at (%d, %d)", row[c], r, c)
			}
		}
	}

	return grid, nil
}

func countSquares(input string) (int, error) {
	grid, err := parseGrid(input)
	if err != nil {
		return 0, err
	}

	rows := len(grid)
	cols := len(grid[0])
	treeCols := make([][]int, rows)

	for r, row := range grid {
		for c := 0; c < cols; c++ {
			if row[c] == '#' {
				treeCols[r] = append(treeCols[r], c)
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

type point struct {
	r, c int
}

func countAllSquares(input string) (int, error) {
	grid, err := parseGrid(input)
	if err != nil {
		return 0, err
	}

	rows := len(grid)
	cols := len(grid[0])
	var trees []point
	for r, row := range grid {
		for c := 0; c < cols; c++ {
			if row[c] == '#' {
				trees = append(trees, point{r, c})
			}
		}
	}

	count := 0
	for i := 0; i < len(trees); i++ {
		a := trees[i]
		for j := 0; j < len(trees); j++ {
			if i == j {
				continue
			}
			b := trees[j]
			dr := b.r - a.r
			dc := b.c - a.c

			cr, cc := b.r-dc, b.c+dr
			dr2, dc2 := a.r-dc, a.c+dr
			if cr >= 0 && cr < rows && cc >= 0 && cc < cols &&
				dr2 >= 0 && dr2 < rows && dc2 >= 0 && dc2 < cols &&
				grid[cr][cc] == '#' && grid[dr2][dc2] == '#' {
				count++
			}
		}
	}

	return count / 4, nil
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

	allCount, err := countAllSquares(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error counting all squares: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(count)
	fmt.Println(allCount)
}
