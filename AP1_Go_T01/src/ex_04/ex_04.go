package main

import (
	"fmt"
	"sort"
	"src/common"
	"strings"
	"time"
)

const shortForm = "2006-01-02"

type Visit struct {
	Specialization string
	Date           time.Time
}

type Storage struct {
	visits map[string][]Visit
}

type UserNotFound struct{}

func (e *UserNotFound) Error() string {
	return "user not found\n"
}

func NewStorage() *Storage {
	return &Storage{
		visits: make(map[string][]Visit),
	}
}

func (s *Storage) AddVisit(fullName string, visit Visit) {
	index := sort.Search(len(s.visits[fullName]), func(i int) bool {
		return (s.visits[fullName][i].Date.Before(visit.Date))
	})

	s.visits[fullName] = append(s.visits[fullName], Visit{})
	copy(s.visits[fullName][index+1:], s.visits[fullName][index:])
	s.visits[fullName][index] = visit
}

func (s *Storage) GetVisits(fullName string) ([]Visit, error) {
	visits, exist := s.visits[fullName]
	if !exist {
		return nil, &UserNotFound{}
	}
	return visits, nil
}

func (s *Storage) GetLastVisit(fullName string) (Visit, error) {
	visits, exist := s.visits[fullName]
	if !exist {
		return Visit{}, &UserNotFound{}
	}
	return visits[0], nil
}

func (s *Storage) printStorage() {
	for name, visitInfo := range s.visits {
		for i, v := range visitInfo {
			fmt.Println(i, name, v.Specialization, v.Date.Format(shortForm))
		}
	}
}

func getInput(promt string) (string, error) {
	fmt.Printf("%s", promt)
	str, err := common.ReadString()
	for str == "" && err == nil {
		fmt.Print("Incorrect! Try again: ")
		str, err = common.ReadString()
	}

	if err != nil {
		return "", err
	}

	return str, nil
}

func getDate(promt string) (time.Time, error) {
	zeroTime := time.Unix(0, 0)
	dateStr, err := getInput(promt)
	if err != nil {
		return zeroTime, err
	}

	date, err := time.Parse(shortForm, dateStr)
	for err != nil {
		fmt.Print("Date format error! ")
		dateStr, err = getInput(promt)
		if err != nil {
			return zeroTime, err
		}
		date, err = time.Parse(shortForm, dateStr)
	}

	return date, nil
}

func save(s *Storage) error {
	fullName, err := getInput("Input fullname: ")
	if err != nil {
		return fmt.Errorf("read input error: %w", err)
	}

	specialization, err := getInput("Input specialization: ")
	if err != nil {
		return fmt.Errorf("read input error: %w", err)
	}

	date, err := getDate("Input date (YYYY-MM-DD): ")
	if err != nil {
		return fmt.Errorf("read input error: %w", err)
	}

	s.AddVisit(fullName, Visit{Specialization: specialization, Date: date})

	return nil
}

func getHistory(s *Storage) error {
	fmt.Print("Input fullname: ")
	fullName, err := common.ReadString()
	if err != nil {
		return fmt.Errorf("read input error: %w", err)
	}

	visits, err := s.GetVisits(fullName)
	if err != nil {
		return fmt.Errorf("get visits error: %w", err)
	}

	if len(visits) == 0 {
		fmt.Println("No visits found")
		return nil
	}

	fmt.Println("Visit history:")
	for i, v := range visits {
		fmt.Printf("%d. %s - %s\n", i+1, v.Specialization, v.Date.Format(shortForm))
	}

	return nil
}

func getLastVisit(s *Storage) error {
	fmt.Print("Input fullname: ")
	fullName, err := common.ReadString()
	if err != nil {
		return fmt.Errorf("read input error: %w", err)
	}

	visit, err := s.GetLastVisit(fullName)
	if err != nil {
		return fmt.Errorf("get last visit error: %w", err)
	}

	fmt.Println(visit.Specialization, "-", visit.Date.Format(shortForm))

	return nil
}

func main() {
	storage := NewStorage()

	for {
		fmt.Printf("Enter option (Save/GetHistory/GetLastVisit/Exit): ")
		option, err := common.ReadString()
		if err != nil {
			fmt.Printf("Input error: %v", err)
		}

		switch strings.ToLower(option) {
		case "save":
			if err := save(storage); err != nil {
				fmt.Printf("Save error: %v", err)
			}
		case "gethistory":
			if err := getHistory(storage); err != nil {
				fmt.Printf("GetHistory: %v", err)
			}
		case "getlastvisit":
			if err := getLastVisit(storage); err != nil {
				fmt.Printf("GetLastVisit: %v", err)
			}
		case "exit":
			return
		default:
			fmt.Printf("Unknown option: \"%s\"\n", option)
		}
	}
}
