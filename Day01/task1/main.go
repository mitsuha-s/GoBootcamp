package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var left, right float64
	var operator rune

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Input left operand")
	left, er := InputOperand(reader)
	for er != nil {
		fmt.Println(er)
		left, er = InputOperand(reader)
	}

	fmt.Println("Input operator")
	operator, er = InputOperator(reader)
	for er != nil {
		fmt.Println(er)
		operator, er = InputOperator(reader)
	}

	fmt.Println("Input right operand")
	right, er = InputOperand(reader)
	for er != nil {
		fmt.Println(er)
		right, er = InputOperand(reader)
	}

	fmt.Printf("%.3f\n", Calculate(left, right, operator))
}
