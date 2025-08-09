package lru

// type T any // already declared in package main in other file

// common application of a combo of linked list and hash map
type Node struct {
	key, value int
	prev, next *Node
}

type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node
	tail     *Node
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     &Node{},
		tail:     &Node{},
	}
}

// O(1) for get and put operations
func (this *LRUCache) Get(key int) int {
	if node, exists := this.cache[key]; exists {
		this.moveToFront(node)
		return node.value
	}
	return -1
}

func (this *LRUCache) Put(key int, value int) {
	if node, exists := this.cache[key]; exists {
		node.value = value
		this.moveToFront(node)
	} else {
		newNode := &Node{key: key, value: value}
		this.cache[key] = newNode
		this.moveToFront(newNode)
		if len(this.cache) > this.capacity {
			this.removeLRU()
		}
	}
}

func (this *LRUCache) moveToFront(node *Node) {
	this.removeFromList(node)
	this.addToFront(node)
}

func (this *LRUCache) addToFront(node *Node) {
	node.prev = this.head
	node.next = this.head.next
	if this.head.next != nil {
		this.head.next.prev = node
	}
	this.head.next = node
	if this.tail.prev == nil {
		this.tail.prev = node
	}
}

func (this *LRUCache) removeFromList(node *Node) {
	if node.prev != nil {
		node.prev.next = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	}
	if this.tail.prev == node {
		this.tail.prev = node.prev
	}
}

// remove least recently used
func (this *LRUCache) removeLRU() {
	if this.tail.prev == nil {
		return
	}
	lru := this.tail.prev
	this.removeFromList(lru)
	delete(this.cache, lru.key)
}
