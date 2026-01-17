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

func (c *lruCache) Put(key, value string) {
	if n, exists := c.cache[key]; exists {
		n.value = value
		c.moveToFront(n)
		return
	}

	if len(c.cache) >= c.capacity {
		c.removeLast()
	}

	newNode := &node{key: key, value: value}
	c.cache[key] = newNode
	c.addToFront(newNode)
}

func (c *lruCache) Get(key string) (string, bool) {
	n, exists := c.cache[key]
	if !exists {
		return "", false
	}

	c.moveToFront(n)
	return n.value, true
}

func (c *lruCache) addToFront(n *node) {
	n.prev = c.head
	n.next = c.head.next
	c.head.next.prev = n
	c.head.next = n
}

func (c *lruCache) removeNode(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *lruCache) moveToFront(n *node) {
	c.removeNode(n)
	c.addToFront(n)
}

func (c *lruCache) removeLast() {
	if c.tail.prev == c.head {
		return
	}
	last := c.tail.prev
	c.removeNode(last)
	delete(c.cache, last.key)
}
