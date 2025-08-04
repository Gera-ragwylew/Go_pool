package main

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

type TestRes struct {
	intRes  int
	boolRes bool
}

func TestLogic1(t *testing.T) {
	testCache := NewCache[string, int](5)
	testCache.Set("a", 1)
	testCache.Set("b", 2)
	testCache.Set("c", 3)
	testCache.Set("d", 4)
	testCache.Set("e", 5)
	testCache.Set("f", 6)

	var result TestRes
	result.intRes, result.boolRes = testCache.Get("a")

	expected := TestRes{0, false}

	if result != expected {
		t.Errorf("Result :%v; expected:%v", result, expected)
	}
}

func TestLogic2(t *testing.T) {
	testCache := NewCache[string, int](5)
	testCache.Set("a", 1)
	testCache.Set("b", 2)
	testCache.Set("c", 3)
	testCache.Set("d", 4)
	testCache.Set("e", 5)
	testCache.Get("a")
	testCache.Set("f", 6)

	var result TestRes
	result.intRes, result.boolRes = testCache.Get("b")

	expected := TestRes{0, false}

	if result != expected {
		t.Errorf("Result :%v; expected:%v", result, expected)
	}
}

type CacheEntry struct{}

var cache = NewCache[string, CacheEntry](10)

func TestRaceCondition(t *testing.T) {
	const numworkers = 100
	const iterationsPerWorker = 1000
	wg := sync.WaitGroup{}
	wg.Add(numworkers)
	startTime := time.Now()

	for i := range numworkers {
		go func(workerID int) {
			defer wg.Done()

			for j := range iterationsPerWorker {
				key := fmt.Sprintf("key-%d-%d", workerID, j)
				value := CacheEntry{}

				cache.Set(key, value)
				_, _ = cache.Get(key)
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("Test completed in %v\n", time.Since(startTime))
}
