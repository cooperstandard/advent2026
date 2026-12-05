package day02

import "testing"

func TestPart2(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"rybryb", "32"},
		{"vrvbvg", "33"},
		{"groovyyoyo", "55"},
		{"roygbvroygbvroygbv", "103"},
		{"rybryb\n", "32"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := Part2(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("Part2(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
}
