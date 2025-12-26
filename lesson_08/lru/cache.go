package lru

type LruCache interface {
	Put(key, value string)
	Get(key string) (string, bool)
}

type node struct {
	key   string
	value string
	prev  *node
	next  *node
}

type lruCache struct {
	capacity int
	cache    map[string]*node
	head     *node
	tail     *node
}

func NewLruCache(capacity int) LruCache {
	head := &node{}
	tail := &node{}
	head.next = tail
	tail.prev = head
	return &lruCache{
		capacity: capacity,
		cache:    make(map[string]*node),
		head:     head,
		tail:     tail,
	}
}

func (c *lruCache) removeNode(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *lruCache) addToFront(n *node) {
	n.next = c.head.next
	n.prev = c.head
	c.head.next.prev = n
	c.head.next = n
}

func (c *lruCache) moveToFront(n *node) {
	c.removeNode(n)
	c.addToFront(n)
}

func (c *lruCache) removeLRU() {
	if c.tail.prev == c.head {
		return
	}
	lru := c.tail.prev
	c.removeNode(lru)
	delete(c.cache, lru.key)
}

func (c *lruCache) Put(key, value string) {
	if n, exists := c.cache[key]; exists {
		n.value = value
		c.moveToFront(n)
		return
	}
	if len(c.cache) >= c.capacity {
		c.removeLRU()
	}
	newNode := &node{key: key, value: value}
	c.cache[key] = newNode
	c.addToFront(newNode)
}

func (c *lruCache) Get(key string) (string, bool) {
	if n, exists := c.cache[key]; exists {
		c.moveToFront(n)
		return n.value, true
	}
	return "", false
}
