package main

import (
	"flag"
	"fmt"
	"strconv"
)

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

	return N, M, nil
}

func generator(K, N int) chan int {
	c1 := make(chan int)
	go func() {
		defer close(c1)
		for i := K; i <= N; i++ {
			//fmt.Println("generator send c1", i)
			c1 <- i
		}
	}()
	return c1
}

func square(c1 <-chan int) chan int {
	c2 := make(chan int)
	go func() {
		defer close(c2)
		for res := range c1 {
			// fmt.Println("square accept c1", res)
			res *= res
			// fmt.Println("square send c2", res)
			c2 <- res
		}
	}()
	return c2
}

func main() {
	// f, err := os.Create("trace.out")
	// if err != nil {
	// 	panic(err)
	// }
	// defer f.Close()

	// err = trace.Start(f)
	// if err != nil {
	// 	panic(err)
	// }
	// defer trace.Stop()

	K, N, err := inputCheck()
	if err != nil {
		fmt.Printf("input check error: %v", err)
		return
	}

	c1 := generator(K, N)
	c2 := square(c1)

	for res := range c2 {
		//fmt.Println("main accept c2")
		fmt.Println(res)
	}
}
