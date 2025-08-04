package main

import (
	"flag"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"sync"
	"time"
)

type GoroutineInfo struct {
	ID    int
	Sleep time.Duration
}

func inputCheck() (int, int, error) {
	flag.Parse()
	if flag.NArg() != 2 {
		return 0, 0, fmt.Errorf("invalid number of arguments")
	}

	N, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		return 0, 0, fmt.Errorf("atoi arg 0 error: %w", err)
	}

	M, err := strconv.Atoi(flag.Arg(1))
	if err != nil {
		return 0, 0, fmt.Errorf("atoi arg 1 error: %w", err)
	}

	if N <= 0 || M <= 0 {
		return 0, 0, fmt.Errorf("invalid arguments")
	}

	return N, M, nil
}

func goroutineSleep(id, maxTime int, mu *sync.Mutex, wg *sync.WaitGroup, goroutines *[]GoroutineInfo) {
	defer wg.Done()

	randTime := rand.Intn(maxTime + 1)
	sleepDuration := time.Duration(randTime) * time.Millisecond

	mu.Lock()
	*goroutines = append(*goroutines, GoroutineInfo{
		ID:    id,
		Sleep: sleepDuration,
	})
	mu.Unlock()

	time.Sleep(sleepDuration)
}

func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	goroutines := make([]GoroutineInfo, 0)

	N, M, err := inputCheck()
	if err != nil {
		fmt.Printf("input check error: %v", err)
		return
	}

	for i := range N {
		wg.Add(1)
		go goroutineSleep(i, M, &mu, &wg, &goroutines)
	}
	wg.Wait()

	sort.Slice(goroutines, func(i, j int) bool {
		return goroutines[i].Sleep > goroutines[j].Sleep
	})

	for _, g := range goroutines {
		fmt.Println("Goroutine №", g.ID, "-", g.Sleep)
	}
}
