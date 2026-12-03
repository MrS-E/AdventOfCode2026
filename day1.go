//go:build day1

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func multiplyTopThreeIDs(input string) (int, error) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return 0, fmt.Errorf("empty input")
	}

	counts := make(map[int]int)
	for _, f := range fields {
		id, err := strconv.Atoi(f)
		if err != nil {
			return 0, fmt.Errorf("invalid ID %q: %w", f, err)
		}
		counts[id]++
	}

	if len(counts) < 3 {
		return 0, fmt.Errorf("expected at least 3 distinct IDs, got %d", len(counts))
	}

	type idCount struct {
		id    int
		count int
	}
	var top [3]idCount

	for id, count := range counts {
		if count > top[0].count {
			top[2] = top[1]
			top[1] = top[0]
			top[0] = idCount{id: id, count: count}
		} else if count > top[1].count {
			top[2] = top[1]
			top[1] = idCount{id: id, count: count}
		} else if count > top[2].count {
			top[2] = idCount{id: id, count: count}
		}
	}

	return top[0].id * top[1].id * top[2].id, nil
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

	result, err := multiplyTopThreeIDs(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating result: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}
