//go:build day3

package main

import "testing"

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{
			name: "one square corners",
			input: `
#...#
.....
.....
.....
#...#
`,
			want: 1,
		},
		{
			name: "one square 4x4 offset",
			input: `
.#..#
.....
.....
.#..#
.....
`,
			want: 1,
		},
		{
			name: "one square 2x2 center",
			input: `
.....
.....
.##..
.##..
.....
`,
			want: 1,
		},
		{
			name: "one square dense noise",
			input: `
#.###
.##.#
##.##
.#.#.
.##.#
`,
			want: 1,
		},
		{
			name: "two squares concentric",
			input: `
#..#
.##.
.##.
#..#
`,
			want: 2,
		},
		{
			name: "two squares overlapping",
			input: `
#...#
.....
..#.#
.....
#.#.#
`,
			want: 2,
		},
		{
			name: "two squares 7x7",
			input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`,
			want: 2,
		},
		{
			name: "two squares diagonal",
			input: `
.##..
.##.#
.....
#.##.
..##.
`,
			want: 2,
		},
		{
			name: "five squares",
			input: `
#.#.#
.....
#.#.#
.....
#.#.#
`,
			want: 5,
		},
		{
			name: "thirty squares full 5x5",
			input: `
#####
#####
#####
#####
#####
`,
			want: 30,
		},
		{
			name:  "1x1 grid",
			input: "#",
			want:  0,
		},
		{
			name:    "empty input",
			input:   "   \n  \n",
			wantErr: true,
		},
		{
			name: "jagged rows",
			input: `
#.#
#..#
`,
			wantErr: true,
		},
		{
			name: "invalid character",
			input: `
#.#
#x#
`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countSquares(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (count=%d)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("countSquares() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCountAllSquares(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{
			name: "rotated diamond 3x3",
			input: `
.#.
#.#
.#.
`,
			want: 1,
		},
		{
			name: "rotated 4x4 knight-move square",
			input: `
.#..
...#
#...
..#.
`,
			want: 1,
		},
		{
			name: "full 5x5 grid",
			input: `
#####
#####
#####
#####
#####
`,
			want: 50,
		},
		{
			name:  "1x1 grid",
			input: "#",
			want:  0,
		},
		{
			name:    "empty input",
			input:   "   \n  \n",
			wantErr: true,
		},
		{
			name: "jagged rows",
			input: `
#.#
#..#
`,
			wantErr: true,
		},
		{
			name: "invalid character",
			input: `
#.#
#x#
`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countAllSquares(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (count=%d)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("countAllSquares() = %d, want %d", got, tc.want)
			}
		})
	}
}
