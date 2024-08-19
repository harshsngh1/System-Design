package LRU

import (
	"container/list"
	"fmt"
	"sync"
)

type LRUCache struct {
	capacity int
	Cache    map[string]*list.Element
	ll       *list.List
	mutex    sync.Mutex
}

type Node struct {
	key   string
	value interface{}
}

func NewLRUCache(capacity int) *LRUCache {
	lruCache := &LRUCache{
		capacity: capacity,
		Cache:    make(map[string]*list.Element),
		ll:       list.New(),
	}
	return lruCache
}

func (lru *LRUCache) Get(key string) interface{} {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()
	if element, found := lru.Cache[key]; found {
		lru.ll.MoveToFront(element)
		return element.Value.(*Node).value
	}
	return nil
}
func (lru *LRUCache) Put(key string, value interface{}) {
	lru.mutex.Lock()
	defer lru.mutex.Unlock()
	if element, found := lru.Cache[key]; found {
		element.Value.(*Node).value = value
		lru.ll.MoveToFront(element)
		return
	}
	if lru.ll.Len() >= lru.capacity {
		backElement := lru.ll.Back()
		if backElement != nil {
			lru.ll.Remove(backElement)
			delete(lru.Cache, backElement.Value.(*Node).key)
		}
	}
	node := &Node{key: key, value: value}
	frontElement := lru.ll.PushFront(node)
	lru.Cache[key] = frontElement
}

func main() {
	cache := NewLRUCache(2)

	cache.Put("1", "one")
	cache.Put("2", "two")
	fmt.Println(cache.Get("1")) // returns "one"
	cache.Put("3", "three")     // evicts key "2"
	fmt.Println(cache.Get("2")) // returns nil (not found)
	cache.Put("4", "four")      // evicts key "1"
	fmt.Println(cache.Get("1")) // returns nil (not found)
	fmt.Println(cache.Get("3")) // returns "three"
	fmt.Println(cache.Get("4")) // returns "four"
}
