package main

import (
	"fmt"
	"sort"
	"src/common"
	"strings"
)

type Pair struct {
	Key   string
	Value int
}

func makeMap(str string) map[string]int {
	m := make(map[string]int)
	s := strings.Split(str, " ")
	for _, item := range s {
		if item != "" {
			m[item]++
		}
	}
	return m
}

func sortSlice(m map[string]int) ([]Pair, error) {
	if len(m) == 0 {
		return nil, fmt.Errorf("invalid map")
	}

	pairs := make([]Pair, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, Pair{k, v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Value == pairs[j].Value {
			return pairs[i].Key < pairs[j].Key
		}
		return pairs[i].Value > pairs[j].Value
	})

	return pairs, nil
}

func cutStr(s []Pair, num int64) (string, error) {
	if num < 0 {
		return "", fmt.Errorf("number must be positive")
	}

	if num > int64(len(s)) {
		num = int64(len(s))
	}

	res := ""
	for i := range num {
		res += s[i].Key
		if i < num-1 {
			res += " "
		}
	}

	return res, nil
}

func main() {
	fmt.Printf("Input string: ")
	str, err := common.ReadString()
	if err != nil {
		fmt.Printf("Input error: %v", err)
		return
	}

	num, err := common.ReadNum[int64]("Input number: ")
	if err != nil {
		fmt.Printf("Input error: %v", err)
		return
	}

	m := makeMap(str)
	if len(m) == 0 {
		fmt.Printf("%s", str)
		return
	}

	s, err := sortSlice(m)
	if err != nil {
		fmt.Printf("Sort error: %v", err)
		return
	}

	resStr, err := cutStr(s, num)
	if err != nil {
		fmt.Printf("Cut error: %v", err)
		return
	}

	println(resStr)
}
