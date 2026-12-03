//go:build day1

package main

import "testing"

func TestMultiplyTopThreeIDs(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{
			name: "puzzle example",
			input: `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`,
			want: 186276,
		},
		{
			name:    "empty input",
			input:   "  \n\t ",
			wantErr: true,
		},
		{
			name:    "fewer than three distinct IDs",
			input:   "10\n20\n10\n",
			wantErr: true,
		},
		{
			name:    "invalid ID",
			input:   "10\nabc\n20\n30\n",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := multiplyTopThreeIDs(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result=%d)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("multiplyTopThreeIDs() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMultiplyLeastThreeIDs(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{
			name: "puzzle example",
			input: `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`,
			want: 193050,
		},
		{
			name:    "empty input",
			input:   "  \n\t ",
			wantErr: true,
		},
		{
			name:    "fewer than three distinct IDs",
			input:   "10\n20\n10\n",
			wantErr: true,
		},
		{
			name:    "invalid ID",
			input:   "10\nabc\n20\n30\n",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := multiplyLeastThreeIDs(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result=%d)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("multiplyLeastThreeIDs() = %d, want %d", got, tc.want)
			}
		})
	}
}
