package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func inputCheck() (int, error) {
	flag.Parse()
	if flag.NArg() != 1 {
		return 0, fmt.Errorf("invalid number of arguments")
	}

	N, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		return 0, fmt.Errorf("atoi arg 0 error: %w", err)
	}

	if N < 1 {
		return 0, fmt.Errorf("arguments must be positive: %w", err)
	}

	return N, nil
}

func main() {
	K, err := inputCheck()
	if err != nil {
		fmt.Printf("input check error: %v", err)
		return
	}

	termChan := make(chan os.Signal, 1)
	signal.Notify(termChan, syscall.SIGINT, syscall.SIGTERM)
	done := make(chan struct{})

	go func() {
		for i := 0; ; i++ {
			select {
			case <-done:
				return
			default:
				fmt.Printf("Tick %v since %v\n", i/K, i)
				time.Sleep(time.Second)
			}
		}
	}()

	<-termChan
	close(done)
	fmt.Println("Termination")
}
