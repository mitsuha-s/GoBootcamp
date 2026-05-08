package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type word struct {
	key   string
	value int
}

func ToMap(s string) map[string]int {
	words := make(map[string]int)
	for _, word := range strings.Fields(s) {
		words[word]++
	}

	return words
}

func ToWordslice(mapwords map[string]int) []word {
	var words []word

	for key := range mapwords {
		words = append(words, word{key, mapwords[key]})
	}

	return words
}

func InputAmount(reader *bufio.Reader) (int, error) {
	line, err := reader.ReadString('\n')

	if err != nil {
		return 0, fmt.Errorf("Invalid input: %s. Please enter a integer", err)
	}

	line = strings.TrimSuffix(line, "\n")
	res, err := strconv.Atoi(line)

	if err != nil {
		err = fmt.Errorf("Invalid input: %s. Please enter a integer", line)
	}

	return res, err
}
