package resolver

import (
	"sync"
	"time"
)

// node is one element in the doubly linked list.
type node struct {
	key    string
	rrtype uint16
	value  [][]byte
	expiry time.Time
	prev   *node
	next   *node
}

// LRUCache is a fixed-size cache using a hashmap + doubly linked list.
//
// List order: head <-> [LRU] <-> ... <-> [MRU] <-> tail
//
//   - Most recently used is near tail
//   - Least recently used is near head (evicted when full)
type LRUCache struct {
	mu       sync.Mutex
	capacity int
	cache    map[string]*node // key = "name:type"
	head     *node            // sentinel head (not a real entry)
	tail     *node            // sentinel tail (not a real entry)
}

func NewLRUCache(capacity int) *LRUCache {
	head := &node{}
	tail := &node{}
	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*node),
		head:     head,
		tail:     tail,
	}
}

func cacheKey(name string, rrtype uint16) string {
	return name + ":" + string(rune(rrtype))
}

// Get returns cached records or nil on miss/expiry.
func (c *LRUCache) Get(name string, rrtype uint16) [][]byte {
	c.mu.Lock()
	defer c.mu.Unlock()

	n, ok := c.cache[cacheKey(name, rrtype)]
	if !ok {
		return nil
	}

	if time.Now().After(n.expiry) {
		c.remove(cacheKey(name, rrtype))
		return nil
	}

	// Move to end (most recently used)
	c.evict(n)
	c.addToEnd(n)

	return n.value
}

// Set stores records with a TTL. Evicts LRU entry if over capacity.
func (c *LRUCache) Set(name string, rrtype uint16, records [][]byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	k := cacheKey(name, rrtype)

	if _, ok := c.cache[k]; ok {
		c.remove(k)
	}

	n := &node{
		key:    k,
		rrtype: rrtype,
		value:  records,
		expiry: time.Now().Add(ttl),
	}
	c.addToEnd(n)
	c.cache[k] = n

	if len(c.cache) > c.capacity {
		// Evict least recently used (node right after head)
		c.remove(c.head.next.key)
	}
}

// evict removes a node from the list (but not from the map).
func (c *LRUCache) evict(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev = nil
	n.next = nil
}

// remove evicts the node and deletes it from the map.
func (c *LRUCache) remove(k string) {
	n, ok := c.cache[k]
	if !ok {
		return
	}
	c.evict(n)
	delete(c.cache, k)
}

// addToEnd inserts a node just before the tail (most recently used position).
func (c *LRUCache) addToEnd(n *node) {
	n.next = c.tail
	n.prev = c.tail.prev

	c.tail.prev.next = n
	c.tail.prev = n
}
