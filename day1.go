//go:build day1

package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

func countIDs(input string) (map[int]int, error) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, fmt.Errorf("empty input")
	}

	counts := make(map[int]int)
	for _, f := range fields {
		id, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("invalid ID %q: %w", f, err)
		}
		counts[id]++
	}

	if len(counts) < 3 {
		return nil, fmt.Errorf("expected at least 3 distinct IDs, got %d", len(counts))
	}

	return counts, nil
}

func multiplyTopThreeIDs(input string) (int, error) {
	counts, err := countIDs(input)
	if err != nil {
		return 0, err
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

func multiplyLeastThreeIDs(input string) (int, error) {
	counts, err := countIDs(input)
	if err != nil {
		return 0, err
	}

	type idCount struct {
		id    int
		count int
	}
	bottom := [3]idCount{
		{count: math.MaxInt},
		{count: math.MaxInt},
		{count: math.MaxInt},
	}

	for id, count := range counts {
		if count < bottom[0].count {
			bottom[2] = bottom[1]
			bottom[1] = bottom[0]
			bottom[0] = idCount{id: id, count: count}
		} else if count < bottom[1].count {
			bottom[2] = bottom[1]
			bottom[1] = idCount{id: id, count: count}
		} else if count < bottom[2].count {
			bottom[2] = idCount{id: id, count: count}
		}
	}

	return bottom[0].id * bottom[1].id * bottom[2].id, nil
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

	leastResult, err := multiplyLeastThreeIDs(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error calculating least common result: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
	fmt.Println(leastResult)
}
