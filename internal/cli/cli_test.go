package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"help", []string{"-help"}, 0, "Usage: aoc"},
		{"missing day", nil, 1, "-day must be between 1 and 12"},
		{"day below range", []string{"-day", "0"}, 1, "-day must be between 1 and 12"},
		{"day above range", []string{"-day", "13"}, 1, "-day must be between 1 and 12"},
		{"invalid part", []string{"-day", "1", "-part", "3"}, 1, "-part must be 1 or 2"},
		{"invalid number", []string{"-day", "one"}, 1, "invalid value"},
		{"unknown flag", []string{"-unknown"}, 1, "flag provided but not defined"},
		{"positional argument", []string{"-day", "1", "extra"}, 1, "unexpected positional arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(tt.args, strings.NewReader(""), &stdout, &stderr)
			if code != tt.code || !strings.Contains(stderr.String(), tt.want) {
				t.Fatalf("got code %d, stderr %q; want code %d containing %q", code, stderr.String(), tt.code, tt.want)
			}
			if stdout.Len() != 0 {
				t.Fatalf("unexpected stdout: %q", stdout.String())
			}
		})
	}
}

func TestRunUnimplementedParts(t *testing.T) {
	for day := 1; day <= 12; day++ {
		for part := 1; part <= 2; part++ {
			t.Run(fmt.Sprintf("day%02d/part%d", day, part), func(t *testing.T) {
				var stdout, stderr bytes.Buffer
				args := []string{"-day", fmt.Sprint(day), "-part", fmt.Sprint(part), "-input", "-"}
				code := Run(args, strings.NewReader("example\n"), &stdout, &stderr)
				want := fmt.Sprintf("error: day %02d part %d: part %d is not implemented\n", day, part, part)
				if code != 1 || stderr.String() != want || stdout.Len() != 0 {
					t.Fatalf("got code %d, stdout %q, stderr %q; want error %q", code, stdout.String(), stderr.String(), want)
				}
			})
		}
	}
}

func TestRunFileInput(t *testing.T) {
	input := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(input, []byte("example\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Run([]string{"-day", "1", "-input", input}, strings.NewReader(""), &stdout, &stderr)
	want := "error: day 01 part 1: part 1 is not implemented\n"
	if code != 1 || stderr.String() != want || stdout.Len() != 0 {
		t.Fatalf("got code %d, stdout %q, stderr %q; want error %q", code, stdout.String(), stderr.String(), want)
	}
}

func TestRunMissingInput(t *testing.T) {
	input := filepath.Join(t.TempDir(), "missing.txt")
	var stdout, stderr bytes.Buffer
	code := Run([]string{"-day", "1", "-input", input}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "error: reading input") || stdout.Len() != 0 {
		t.Fatalf("got code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}
