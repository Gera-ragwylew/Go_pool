package main

import (
	"container/list"
	"fmt"
	"sync"
)

type elem[K comparable, I any] struct {
	key  K
	item I
}

type Cache[K comparable, I any] struct {
	mu       sync.Mutex
	list     *list.List
	table    map[K]*list.Element
	capacity int
}

func NewCache[K comparable, I any](cap int) *Cache[K, I] {
	return &Cache[K, I]{
		list:     list.New(),
		table:    make(map[K]*list.Element),
		capacity: cap,
	}
}

func (c *Cache[K, I]) Set(key K, item I) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if val, ok := c.table[key]; ok {
		c.list.Remove(val)
	} else if c.list.Len() >= c.capacity {
		oldest := c.list.Back()
		delete(c.table, oldest.Value.(elem[K, I]).key) // Type assertion
		c.list.Remove(oldest)
	}
	elem := c.list.PushFront(elem[K, I]{key, item})
	c.table[key] = elem
}

func (c *Cache[K, I]) Get(key K) (I, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var zeroValue I
	if valPtr, ok := c.table[key]; ok {
		c.list.MoveToFront(valPtr)
		return valPtr.Value.(elem[K, I]).item, true
	}
	return zeroValue, false
}

func (c *Cache[K, I]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.list.Init()
	for k := range c.table {
		delete(c.table, k)
	}
}

func main() {
	myCahce := NewCache[string, int](5)
	myCahce.Set("a", 1)
	myCahce.Set("b", 2)
	myCahce.Set("c", 3)
	myCahce.Set("b", 4)
	myCahce.Set("d", 5)
	myCahce.Set("i", 6)
	myCahce.Set("f", 7)
	myCahce.Set("c", 3)
	myCahce.Set("d", 5)
	fmt.Printf("cap: %v, list: %v, table: %v\n", myCahce.capacity, myCahce.list, myCahce.table)
	for key, v := range myCahce.table {
		fmt.Println("key: ", key, " value: ", v.Value)
	}
	fmt.Println()
	for v := myCahce.list.Front(); v != nil; {
		fmt.Println("value: ", v.Value)
		v = v.Next()
	}

	fmt.Println(myCahce.Get("f"))
	fmt.Println(myCahce.Get("z"))

	myCahce.Clear()
	for v := myCahce.list.Front(); v != nil; {
		fmt.Println("value: ", v.Value)
		v = v.Next()
	}
	for key, v := range myCahce.table {
		fmt.Println("key: ", key, " value: ", v.Value)
	}
	fmt.Printf("cap: %v, list: %v, table: %v\n", myCahce.capacity, myCahce.list, myCahce.table)
}
