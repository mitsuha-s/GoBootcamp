package main

import (
	"bufio"
	"errors"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestInputAmount(t *testing.T) {
	tests := []struct {
		input string
		want  int
		err   error
	}{
		{"8\n", 8, nil},
		{"", 0, errors.New("notnil")},
		{"\n", 0, errors.New("notnil")},
		{"8.\n", 0, errors.New("notnil")},
		{"dflskjl\n", 0, errors.New("notnil")},
		{"--8l\n", 0, errors.New("notnil")},
		{"-8\n", -8, nil},
		{"78292834\n", 78292834, nil},
		{"0\n", 0, nil},
		{"-0\n", 0, nil},
		{"+0\n", 0, nil},
		{"+782\n", 782, nil},
		{"-782\n", -782, nil},
	}

	for _, test := range tests {
		reader := bufio.NewReader(strings.NewReader(test.input))
		got, goterr := InputAmount(reader)
		if got != test.want || ((goterr != nil) != (test.err != nil)) {
			t.Errorf("TestInputAmount(%q) = %v, error is %q", test.input, got, goterr)
		}
	}
}

func mapIsEqual(a map[string]int, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}

	for key, value := range a {
		tmp, exist := b[key]
		if !exist || tmp != value {
			return false
		}
	}

	return true
}

func TestToMap(t *testing.T) {
	tests := []struct {
		input string
		want  map[string]int
	}{
		{"bb bb cc aa aa ii ii ii ooo\n", map[string]int{"bb": 2, "cc": 1, "aa": 2, "ii": 3, "ooo": 1}},
		{"a                         x", map[string]int{"a": 1, "x": 1}},
		{"a                         x\n", map[string]int{"a": 1, "x": 1}},
		{"        a        b         ", map[string]int{"a": 1, "b": 1}},
		{"        a        b         \n", map[string]int{"a": 1, "b": 1}},
	}

	for _, test := range tests {
		got := ToMap(test.input)
		if !mapIsEqual(got, test.want) {
			t.Errorf("ToMap(%q). Expected: %v. Got: %v", test.input, test.want, got)
		}
	}
}

func TestToWordslice(t *testing.T) {
	tests := []struct {
		source map[string]int
		want   []word
	}{
		{map[string]int{"a": 1, "b": 1}, []word{{"a", 1}, {"b", 1}}},
		{map[string]int{}, nil},
		{nil, nil},
		{map[string]int{"apple": 34, "banana": 100, "mango": 89}, []word{{"banana", 100}, {"mango", 89}, {"apple", 34}}},
		{map[string]int{}, nil},
		{map[string]int{"duck": 30, "cat": 9, "cow": 34, "dog": 1}, []word{{"dog", 1}, {"cow", 34}, {"cat", 9}, {"duck", 30}}},
	}

	for _, test := range tests {
		got := ToWordslice(test.source)
		sort.SliceStable(got, func(i, j int) bool { return got[i].key > got[j].key })
		sort.SliceStable(test.want, func(i, j int) bool { return test.want[i].key > test.want[j].key })
		if !slices.Equal(got, test.want) {
			t.Errorf("ToWordslice(%v). Expected: %v. Got: %v", test.source, test.want, got)
		}
	}
}
