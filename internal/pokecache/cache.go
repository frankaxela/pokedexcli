package pokecache

import "time"

type Cache struct {
	cache map[string]cacheEntry
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val byte[]
}

func NewCache(interval time.Duration) {
	var 
}
