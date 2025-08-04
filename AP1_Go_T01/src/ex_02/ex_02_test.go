package main

import "testing"

func TestLogic1(t *testing.T) {
	inputStr := "aa bb cc aa cc cc cc aa ab ac bb"
	inputNum := 3
	expected := "cc aa bb"

	m := makeMap(inputStr)
	s, _ := sortSlice(m)
	result, _ := cutStr(s, int64(inputNum))

	if result != expected {
		t.Errorf("Result string:%s; expected:%s", result, expected)
	}
}

func TestLogic2(t *testing.T) {
	inputStr := ""
	inputNum := 3
	expected := ""

	m := makeMap(inputStr)
	s, _ := sortSlice(m)
	result, _ := cutStr(s, int64(inputNum))

	if result != expected {
		t.Errorf("Result string:%s; expected:%s", result, expected)
	}
}

func TestLogic3(t *testing.T) {
	inputStr := "aa bb cc aa cc cc cc aa ab ac bb"
	inputNum := 123
	expected := "cc aa bb ab ac"

	m := makeMap(inputStr)
	s, _ := sortSlice(m)
	result, _ := cutStr(s, int64(inputNum))

	if result != expected {
		t.Errorf("Result string:%s; expected:%s", result, expected)
	}
}

func TestLogic4(t *testing.T) {
	inputStr := "3      5       7          7          5     7"
	inputNum := 3
	expected := "7 5 3"

	m := makeMap(inputStr)
	s, _ := sortSlice(m)
	result, _ := cutStr(s, int64(inputNum))

	if result != expected {
		t.Errorf("Result string:%s; expected:%s", result, expected)
	}
}

func TestLogic5(t *testing.T) {
	inputStr := "aa ax axx ac abc bxa z zaa"
	inputNum := 8
	expected := "aa abc ac ax axx bxa z zaa"

	m := makeMap(inputStr)
	s, _ := sortSlice(m)
	result, _ := cutStr(s, int64(inputNum))

	if result != expected {
		t.Errorf("Result string:%s; expected:%s", result, expected)
	}
}
