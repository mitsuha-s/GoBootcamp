package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	var amount int
	var wordslice []word

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter words:")
	wordstring, _ := reader.ReadString('\n')

	fmt.Println("Enter number")
	amount, err := InputAmount(reader)
	for err != nil {
		fmt.Println(err)
		amount, err = InputAmount(reader)
	}

	words := ToMap(wordstring)
	wordslice = ToWordslice(words)

	sort.SliceStable(wordslice, func(i, j int) bool {
		return wordslice[i].value > wordslice[j].value || (wordslice[i].value == wordslice[j].value && wordslice[i].key < wordslice[j].key)
	})

	for i := 0; i < len(wordslice) && i < amount; i++ {
		fmt.Print(wordslice[i].key, " ")
	}
}
