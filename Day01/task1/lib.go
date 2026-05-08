package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

func StringIsValid(s string) bool {
	return s == "*" || s == "/" || s == "+" || s == "-"
}

func InputOperand(reader *bufio.Reader) (float64, error) {
	var err error
	var number float64

	line, err := reader.ReadString('\n')

	if err != nil {
		return number, fmt.Errorf("Invalid input: %s. Please enter a number", err)
	}

	line = strings.TrimSuffix(line, "\n")

	number, err = strconv.ParseFloat(line, 64)

	if err != nil {
		err = fmt.Errorf("Invalid input: %s. Please enter a number", line)
	}

	return number, err
}

func InputOperator(reader *bufio.Reader) (rune, error) {
	var err error
	var operator rune

	line, err := reader.ReadString('\n')

	if err != nil {
		return operator, fmt.Errorf("Invalid input: %s. Please enter a operator", err)
	}

	line = strings.TrimSuffix(line, "\n")

	if !StringIsValid(line) {
		return operator, fmt.Errorf("Invalid input. Please enter one of the operators: +, -, *, /")
	}

	operator, _ = utf8.DecodeRuneInString(line)
	return operator, err
}

func Calculate(left float64, right float64, operator rune) float64 {
	var res float64

	switch operator {
	case '+':
		res = left + right
	case '-':
		res = left - right
	case '*':
		res = left * right
	case '/':
		res = left / right
	}

	return res
}
