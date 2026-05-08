package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func GetNumbers(Kstr string, Nstr string) (K, N int, err error) {
	K, err = strconv.Atoi(Kstr)
	if err != nil {
		return
	}

	N, err = strconv.Atoi(Nstr)
	if err != nil {
		return
	}

	return
}

func Generator(K, N int) <-chan int {
	out := make(chan int)

	go func() {
		for i := K; i <= N; i++ {
			out <- i
		}
		close(out)
	}()

	return out
}

func Square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		for x := range in {
			out <- (x * x)
		}
		close(out)
	}()

	return out
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("Invalid arguments. Plese, run the program this way: \"./program K N\", where K and N are integers")
	}

	K, N, err := GetNumbers(os.Args[1], os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	ch := Square(Generator(K, N))

	for x := range ch {
		fmt.Println(x)
	}
}
