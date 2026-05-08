package main

import (
	"bufio"
	"errors"
	// "fmt"
	"slices"
	"strings"
	"testing"
)

var visits = map[string][]visit{
	"IVANOV IVAN IVANICH": {{"THERAPIST", "2026-01-10"}, {"SURGEON", "1999-04-19"}},
	"NEIL WHALE":          {{"PROCTOLOGIST", "2026-03-10"}},
	"MIKE":                {{"THERAPIST", "2003-10-24"}, {"THERAPIST", "1992-12-04"}, {"SOMNOLOGIST", "2005-07-14"}, {"SOMNOLOGIST", "2020-09-01"}},
}

func TestSave(t *testing.T) {
	tests := []struct {
		input         string
		wantPatient   string
		patientVisits []visit
		err           error
	}{
		{"", "", nil, errors.New("notnil")},
		{"\n", "", nil, errors.New("notnil")},
		{"ivan\n", "", nil, errors.New("notnil")},
		{"ivan\nlor\najdshk", "", nil, errors.New("notnil")},
		{"ivan\nlor\najdshk\n", "", nil, errors.New("notnil")},
		{"ivan\nlor\n01-01-2016", "", nil, errors.New("notnil")},
		{"ivan\nlor\n01-01-2016\n", "", nil, errors.New("notnil")},
		{"ivan\nlor\n2026-13-19\n", "", nil, errors.New("notnil")},
		{"ivan\nlor\n2026-02-19\n", "IVAN", []visit{{"LOR", "2026-02-19"}}, nil},
		{"   ivan      \ntherapist\n2026-02-17\n", "IVAN", []visit{{"LOR", "2026-02-19"}, {"THERAPIST", "2026-02-17"}}, nil},
		{"   neil      whale\n   surgeon   \n   2026-03-09   \n", "NEIL WHALE", []visit{{"PROCTOLOGIST", "2026-03-10"}, {"SURGEON", "2026-03-09"}}, nil},
		{"   neil      whale\n   офтальмолог  \n   ывдало  \n", "NEIL WHALE", []visit{{"PROCTOLOGIST", "2026-03-10"}, {"SURGEON", "2026-03-09"}}, errors.New("notnil")},
	}

	for _, test := range tests {
		reader := bufio.NewReader(strings.NewReader(test.input))

		err := Save(reader, visits)

		gotVisits := visits[test.wantPatient]

		if (err != nil) != (test.err != nil) {
			t.Errorf("Want error is %v, got error is %v", test.err, err)
		} else if !slices.Equal(gotVisits, test.patientVisits) {
			t.Errorf("Input: %q, got: %v, want: %v", test.input, gotVisits, test.patientVisits)
		}
	}
}

func TestGetHistory(t *testing.T) {
	tests := []struct {
		input string
		want  []visit
		err   error
	}{
		{"", nil, errors.New("notnil")},
		{"\n", nil, errors.New("notnil")},
		{"\n\n", nil, errors.New("notnil")},
		{"mike", nil, errors.New("notnil")},
		{"mike\n", visits["MIKE"], nil},
		{"     mike\n", visits["MIKE"], nil},
		{"mike      \n", visits["MIKE"], nil},
		{"mIKe      \n", visits["MIKE"], nil},
		{"IVANOV IVAN IVANICH\n", visits["IVANOV IVAN IVANICH"], nil},
		{"    ivanov      IVAN         ivanich    \n", visits["IVANOV IVAN IVANICH"], nil},
		{"notexists\n", nil, errors.New("notnil")},
	}

	for _, test := range tests {
		reader := bufio.NewReader(strings.NewReader(test.input))

		got, err := GetHistory(reader, visits)

		if (err != nil) != (test.err != nil) {
			t.Errorf("Want error is %v, got error is %v", test.err, err)
		} else if test.want != nil && got != nil && &test.want[0] != &got[0] {
			t.Errorf("Got: %v, want%v", got, test.want)
		}
	}
}

func TestGetLastVisits(t *testing.T) {
	tests := []struct {
		input string
		want  string
		err   error
	}{
		{"", "", errors.New("notnil")},
		{"\n", "", errors.New("notnil")},
		{"\n\n", "", errors.New("notnil")},
		{"notexists\n", "", errors.New("notnil")},
		{"  mike  \n  therapist  ", "", errors.New("notnil")},
		{"  mike  \n  therapist  \n", "2003-10-24", nil},
		{"mike\nSOMNOLOGIST\n", "2020-09-01", nil},
		{"mike\n\n", "", errors.New("notnil")},
		{"mike\npsychiatrist\n", "", errors.New("notnil")},
		{"ivanov ivan     ivanich\nsurgeon\n", "1999-04-19", nil},
		{"ivanov ivan     ivanich\ntherapist\n", "2026-01-10", nil},
		{"ivanov ivan     ivanich\npsychiatrist\n", "", errors.New("notnil")},
		{"   neil      whale\npsychiatrist\n", "", errors.New("notnil")},
		{"   neil      whale\nproctologist\n", "2026-03-10", nil},
	}

	for _, test := range tests {
		reader := bufio.NewReader(strings.NewReader(test.input))

		got, err := GetLastVisit(reader, visits)

		if (err != nil) != (test.err != nil) {
			t.Errorf("Want error is %v, got error is %v", test.err, err)
		} else if test.want != got {
			t.Errorf("Got: %v, want%v", got, test.want)
		}
	}
}
