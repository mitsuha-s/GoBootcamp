package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func ReadSlice(reader *bufio.Reader) ([]int, error) {
	var intslice []int

	stringslice, _ := reader.ReadString('\n')

	for _, integer := range strings.Fields(stringslice) {
		i, err := strconv.Atoi(integer)

		if err == nil {
			intslice = append(intslice, i)
		} else {
			return nil, fmt.Errorf("Invalid input: \"%s\". Expected integer", integer)
		}
	}

	return intslice, nil
}

func ReadSlices() ([]int, []int, error) {
	var slice1 []int
	var slice2 []int
	var err error

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter fisrt slice:")
	slice1, err = ReadSlice(reader)

	if err == nil {
		fmt.Println("Enter second slice:")
		slice2, err = ReadSlice(reader)
	}

	return slice1, slice2, err
}

func GetIntersection(slice1 []int, slice2 []int) []int {
	var res []int

	for _, value := range slice1 {
		i := slices.Index(slice2, value)
		if i != -1 {
			res = append(res, value)
			slice2 = append(slice2[:i], slice2[i+1:]...)
		}
	}

	return res
}

func PrintIntersection(intersection []int) {
	for _, i := range intersection {
		fmt.Print(i, " ")
	}
	fmt.Println("")
}
