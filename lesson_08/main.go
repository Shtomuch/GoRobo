package main

import (
	"fmt"
	"lesson_08/lru"
)

func main() {
	cache := lru.NewLruCache(3)

	cache.Put("a", "1")
	cache.Put("b", "2")
	cache.Put("c", "3")

	if val, ok := cache.Get("a"); ok {
		fmt.Println("a:", val)
	}

	cache.Put("d", "4")

	if _, ok := cache.Get("b"); !ok {
		fmt.Println("b was evicted")
	}

	if val, ok := cache.Get("c"); ok {
		fmt.Println("c:", val)
	}

	if val, ok := cache.Get("d"); ok {
		fmt.Println("d:", val)
	}
}
