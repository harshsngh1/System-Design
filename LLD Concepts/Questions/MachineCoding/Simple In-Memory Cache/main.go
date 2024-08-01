package in_memory_cache

import (
	"fmt"
	"sync"
)

type Cache struct {
	mu    sync.Mutex
	cache map[string]interface{}
}

func NewCache() *Cache {
	return &Cache{
		cache: make(map[string]interface{}),
	}
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = value
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.cache[key]
	return val, ok
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.cache, key)
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]interface{})
}

func main() {
	c := NewCache()

	c.Set("Key1", "value1")
	value, ok := c.Get("key1")
	if ok {
		fmt.Println("Get key1:", value)
	} else {
		fmt.Println("Key1 not found")
	}
	c.Delete("key1")
	value, ok = c.Get("key1")
	if ok {
		fmt.Println("Get key1:", value)
	} else {
		fmt.Println("Key1 not found")
	}

	c.Set("key2", "value2")
	c.Clear()
	value, ok = c.Get("key2")
	if ok {
		fmt.Println("Get key2:", value)
	} else {
		fmt.Println("Key2 not found")
	}
}
