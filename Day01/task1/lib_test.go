package main

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestInputOperand(t *testing.T) {
	var tests = []struct {
		input string
		want  float64
		err   error
	}{
		{"12", 0, errors.New("notnil")},
		{"12\n", 12, nil},
		{"", 0, errors.New("notnil")},
		{"\n", 0, errors.New("notnil")},
		{"dhsfkj\n", 0, errors.New("notnil")},
		{"x34\n", 0, errors.New("notnil")},
		{"34i\n", 0, errors.New("notnil")},
		{"34.\n", 34, nil},
		{".99999\n", 0.99999, nil},
		{"38429.u8\n", 0, errors.New("notnil")},
		{"38429.8,\n", 0, errors.New("notnil")},
		{"-89.\n", -89, nil},
		{"-3982930.378423\n", -3982930.378423, nil},
	}

	for _, test := range tests {
		reader := bufio.NewReader(strings.NewReader(test.input))
		got, goterr := InputOperand(reader)
		if got != test.want || ((goterr != nil) != (test.err != nil)) {
			t.Errorf("TestInputOperand(%q) = %v, error is %q", test.input, got, goterr)
		}
	}
}

func TestInputOperator(t *testing.T) {
	var tests = []struct {
		input string
		want  rune
		err   error
	}{
		{"", 0, errors.New("notnil")},
		{"\n", 0, errors.New("notnil")},
		{"a", 0, errors.New("notnil")},
		{"a\n", 0, errors.New("notnil")},
		{"(\n", 0, errors.New("notnil")},
		{"*o\n", 0, errors.New("notnil")},
		{"o*\n", 0, errors.New("notnil")},
		{"*\n", '*', nil},
		{"/\n", '/', nil},
		{"-\n", '-', nil},
		{"+\n", '+', nil},
		{"+-\n", 0, errors.New("notnil")},
		{"dfjhskjd\n", 0, errors.New("notnil")},
		{"-+*/\n", 0, errors.New("notnil")},
	}
	for _, test := range tests {
		reader := bufio.NewReader(strings.NewReader(test.input))
		got, goterr := InputOperator(reader)
		if got != test.want || ((goterr != nil) != (test.err != nil)) {
			t.Errorf("TestInputOperator(%q) = %v, error is %q", test.input, got, goterr)
		}
	}
}
