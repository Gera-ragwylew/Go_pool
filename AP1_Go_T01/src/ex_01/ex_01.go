package main

import (
	"errors"
	"fmt"
	"src/common"
	"strings"
)

func readOperation() (string, error) {
	allowedOps := "+-*/"

	for {
		fmt.Printf("Input operation (%s): ", allowedOps)
		operation, err := common.ReadString()
		if err != nil {
			return "", err
		}

		if len(operation) != 1 || !strings.Contains(allowedOps, operation) {
			fmt.Println("Invalid input")
		} else {
			return operation, err
		}
	}
}

func calculate(num1, num2 float64, operation string) (float64, error) {
	switch operation {
	case "+":
		return num1 + num2, nil
	case "-":
		return num1 - num2, nil
	case "*":
		return num1 * num2, nil
	case "/":
		if num2 == 0 {
			return 0, errors.New("zero division")
		}
		return num1 / num2, nil
	default:
		return 0, fmt.Errorf("unknown operation %s", operation)
	}
}

func formatRes(res float64) string {
	if res == float64(int(res)) {
		return fmt.Sprintf("%d", int(res))
	}
	return fmt.Sprintf("%.3f", res)
}

func main() {
	num1, err := common.ReadNum[float64]("Input left operand: ")
	if err != nil {
		fmt.Printf("Number input error: %v\n", err)
		return
	}

	operation, err := readOperation()
	if err != nil {
		fmt.Printf("Operation input error: %v\n", err)
		return
	}

	num2, err := common.ReadNum[float64]("Input right operand: ")
	if err != nil {
		fmt.Printf("Number input error: %v\n", err)
		return
	}

	res, err := calculate(num1, num2, operation)
	if err != nil {
		fmt.Printf("Calculate error: %v\n", err)
		return
	}

	fmt.Printf("%v %s %v = %s\n", num1, operation, num2, formatRes(res))
}
