package common

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadString() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	_, _ = reader.Discard((reader.Buffered()))
	str, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read error: %w", err)
	}
	return strings.TrimRight(str, "\r\n"), nil
}

func ReadNum[T float64 | int64](helpStr string) (T, error) {
	for {
		fmt.Printf("%s", helpStr)

		strNum, err := ReadString()
		if err != nil {
			return 0, fmt.Errorf("read string error: %w", err)
		}

		var value any
		var parseErr error
		switch any(T(0)).(type) {
		case float64:
			value, parseErr = strconv.ParseFloat(strNum, 64)
		case int64:
			value, parseErr = strconv.ParseInt(strNum, 0, 64)
		}

		if parseErr != nil {
			fmt.Printf("Invalid input: %v\n", parseErr)
		} else {
			return value.(T), nil
		}
	}
}
