package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func Ticker(step uint64) {
	var t uint64
	for i := 0; ; i++ {
		fmt.Printf("Tick %d since %d\n", i, t)
		time.Sleep(time.Duration(step) * time.Second)
		t += step
	}
}

func main() {
	ch := make(chan os.Signal, 1)
	if len(os.Args) != 2 {
		log.Fatal("Invalid arguments. Plese, run the program this way: \"./program K\", where K is a positive integers")
	}

	k, err := strconv.ParseUint(os.Args[1], 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	go Ticker(k)

	<-ch
	fmt.Println("Termination")
}
