package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestMainTask2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"Amount is less words", "aa bb cc aa cc cc cc aa ab ac bb\n3\n", "cc aa bb "},
		{"Empty string", "\n3\n", ""},
		{"Zero amount", "aa bb cc bb\n0\n", ""},
		{"Amount is more words", "aa bb cc bb cc\n7\n", "bb cc aa "},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cmd := exec.Command("go", "run", ".")
			var output bytes.Buffer
			cmd.Stdout = &output

			cmd.Stdin = strings.NewReader(test.input)

			err := cmd.Run()
			if err != nil {
				t.Fatal(err)
			}

			out := strings.Split(output.String(), "\n")

			if out[(len(out)-1)] != test.want {
				t.Errorf("Input %q, got %q, want %q", test.input, out[(len(out)-1)], test.want)
			}
		})
	}
}
