package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestTask3(t *testing.T) {
	tests := []struct {
		name   string
		intput string
		want   string
	}{
		{"standart", "5 3 4 2 1 6\n6 4 2\n", "4 2 6 "},
		{"duplicates1", "5 3 4 2 1 6\n6 4 2 4\n", "4 2 6 "},
		{"duplicates2", "1 1 2 3 4\n1 2\n", "1 2 "},
		{"duplicates3", "1 1 1\n1 1 1\n", "1 1 1 "},
		{"duplicates4", "1 1 1\n1 1\n", "1 1 "},
		{"empty intersection1", "1 2 3 4\n5 6 7 8 \n", "Empty intersection"},
		{"empty intersection2", "\n5 6 7 8 \n", "Empty intersection"},
		{"empty intersection3", "\n\n", "Empty intersection"},
		{"empty intersection4", "1 2 3\n\n", "Empty intersection"},
		{"invalidinput1", "hsafkj\n", "Invalid input"},
		{"invalidinput2", "1 2.8 7\n", "Invalid input"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var res string
			cmd := exec.Command("go", "run", ".")
			cmd.Stdin = strings.NewReader(test.intput)

			var output bytes.Buffer
			var errors bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &errors

			err := cmd.Run()
			if err != nil {
				t.Fatal(err)
			}

			out := strings.Split(output.String(), "\n")
			errs := errors.String()

			if len(out)-2 >= 0 {
				res = out[len(out)-2]
			}

			if errs == "" && res != test.want {
				t.Errorf("Input: %q, want: %q, get: %q", test.intput, test.want, res)
			} else if errs != "" && !strings.Contains(errs, test.want) {
				t.Errorf("Input: %q, want: %q, get: %q", test.intput, test.want, errs)
			}
		})
	}
}
