package main

import (
	"fmt"
	"os"
)

func main() {
	slice1, slice2, err := ReadSlices()

	if err != nil {
		fmt.Fprint(os.Stderr, err)
		return
	}

	intersection := GetIntersection(slice1, slice2)

	if len(intersection) > 0 {
		PrintIntersection(intersection)
	} else {
		fmt.Println("Empty intersection")
	}
}
