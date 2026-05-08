package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"sort"
	"sync"
	"time"
)

type ginfo struct {
	number   int
	duration int
}

func goroutine(duration int, wg *sync.WaitGroup) {
	time.Sleep(time.Duration(duration) * time.Millisecond)
	wg.Done()
}

func printInfo(info []ginfo) {
	for _, i := range info {
		fmt.Printf("goroutine %d, time %d\n", i.number, i.duration)
	}
}

func main() {
	var amount, durationLimit int
	var wg sync.WaitGroup
	info := []ginfo{}

	flag.IntVar(&amount, "n", 0, "Goroutins amount")
	flag.IntVar(&durationLimit, "m", 0, "Goroutine sleep time limit in milliseconds")
	flag.Parse()

	if amount < 0 {
		log.Fatal("Amount is negative. Missing positive number")
	}
	if durationLimit < 1 {
		log.Fatal("Sleep time is not positive. Missing positive number")
	}

	wg.Add(amount)
	for i := range amount {
		duration := rand.Intn(durationLimit)
		info = append(info, ginfo{i, duration})
		go goroutine(duration, &wg)
	}

	wg.Wait()

	sort.Slice(info, func(i, j int) bool {
		return info[i].duration > info[j].duration
	})

	printInfo(info)
}
