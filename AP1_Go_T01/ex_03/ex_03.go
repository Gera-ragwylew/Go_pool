package main

import (
	"fmt"
	"slices"
	"src/common"
	"strconv"
	"strings"
)

func makeNumSlice(str string) ([]int64, error) {
	trimstr := strings.Join(strings.Fields(str), " ")
	strSlice := strings.Split(trimstr, " ")
	intSlice := make([]int64, 0)

	for _, item := range strSlice {
		temp, err := strconv.ParseInt(item, 0, 64)
		if err != nil {
			return nil, err
		}
		intSlice = append(intSlice, temp)
	}
	return intSlice, nil
}

func main() {
	fmt.Printf("Input first sequence of numbers: ")
	str1, err := common.ReadString()
	if err != nil {
		fmt.Printf("Input error: %v", err)
		return
	}

	fmt.Printf("Input second sequence of numbers: ")
	str2, err := common.ReadString()
	if err != nil {
		fmt.Printf("Input error: %v", err)
		return
	}

	s1, err := makeNumSlice(str1)
	if err != nil {
		fmt.Printf("Invalid input: %v", err)
		return
	}

	s2, err := makeNumSlice(str2)
	if err != nil {
		fmt.Printf("Invalid input: %v", err)
		return
	}

	s3 := make([]int64, 0)
	for _, s1Item := range s1 {
		if slices.Contains(s2, s1Item) {
			s3 = append(s3, s1Item)
		}
	}

	if len(s3) == 0 {
		fmt.Println("Empty intersection")
		return
	}

	for i, v := range s3 {
		if i < len(s3)-1 {
			fmt.Printf("%d ", v)
		} else {
			fmt.Printf("%d\n", v)
		}
	}
}
