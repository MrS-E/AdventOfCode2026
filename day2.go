//go:build day2

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func buildIndex(pattern string) (map[byte]int, error) {
	if len(pattern) == 0 {
		return nil, fmt.Errorf("empty pattern")
	}
	index := make(map[byte]int, len(pattern))
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if _, exists := index[c]; exists {
			return nil, fmt.Errorf("duplicate character %q in pattern", c)
		}
		index[c] = i
	}
	return index, nil
}

func totalDistance(pattern, program string) (int, error) {
	index, err := buildIndex(pattern)
	if err != nil {
		return 0, err
	}

	n := len(pattern)
	cur := 0 // starts at pattern[0]
	total := 0

	for i := 0; i < len(program); i++ {
		c := program[i]
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			continue
		}
		target, ok := index[c]
		if !ok {
			return 0, fmt.Errorf("invalid waypoint %q at index %d", c, i)
		}
		dist := (target - cur + n) % n
		if dist == 0 {
			dist = n
		}
		total += dist
		cur = target
	}

	return total, nil
}

func maxRearrangedDistance(pattern, program string) (int, error) {
	index, err := buildIndex(pattern)
	if err != nil {
		return 0, err
	}

	n := len(pattern)
	counts := make([]int, n)
	remaining := 0

	for i := 0; i < len(program); i++ {
		c := program[i]
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			continue
		}
		target, ok := index[c]
		if !ok {
			return 0, fmt.Errorf("invalid waypoint %q at index %d", c, i)
		}
		counts[target]++
		remaining++
	}

	cur := 0 // starts at pattern[0]
	total := 0

	for remaining > 0 {
		for d := n; d >= 1; d-- {
			target := (cur + d) % n
			if counts[target] > 0 {
				counts[target]--
				remaining--
				total += d
				cur = target
				break
			}
		}
	}

	return total, nil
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
	var pattern, program string
	if len(os.Args) > 2 {
		pattern = strings.TrimSpace(os.Args[1])
		program = strings.TrimSpace(os.Args[2])
	} else {
		raw, err := readInput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
			os.Exit(1)
		}
		lines := strings.SplitN(raw, "\n", 2)
		if len(lines) < 2 {
			fmt.Fprintln(os.Stderr, "expected two inputs: pattern and program")
			os.Exit(1)
		}
		pattern = strings.TrimSpace(lines[0])
		program = strings.TrimSpace(lines[1])
	}

	if pattern == "" || program == "" {
		fmt.Fprintln(os.Stderr, "empty pattern or program")
		os.Exit(1)
	}

	dist, err := totalDistance(pattern, program)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating distance: %v\n", err)
		os.Exit(1)
	}

	maxDist, err := maxRearrangedDistance(pattern, program)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating rearranged distance: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(dist)
	fmt.Println(maxDist)
}
