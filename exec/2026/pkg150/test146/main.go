package main

/**
请你设计并实现一个满足  LRU (最近最少使用) 缓存 约束的数据结构。
实现 LRUCache 类：
LRUCache(int capacity) 以 正整数 作为容量 capacity 初始化 LRU 缓存
int get(int key) 如果关键字 key 存在于缓存中，则返回关键字的值，否则返回 -1 。
void put(int key, int value) 如果关键字 key 已经存在，则变更其数据值 value ；如果不存在，则向缓存中插入该组 key-value 。如果插入操作导致关键字数量超过 capacity ，则应该 逐出 最久未使用的关键字。
函数 get 和 put 必须以 O(1) 的平均时间复杂度运行。
*/

type Node struct {
	key   int
	value int
	prev  *Node
	next  *Node
}

type LRUCache struct {
	capacity int
	cache    map[int]*Node // key -> node
	head     *Node
	tail     *Node
}

func Constructor(capacity int) LRUCache {
	head := &Node{}
	tail := &Node{}
	head.next = tail
	tail.prev = head
	lru := LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}
	return lru
}

func (this *LRUCache) moveToHead(node *Node) {
	// 把node从链表中断开
	prev := node.prev
	next := node.next
	prev.next = next
	next.prev = prev

	// 把node加到head之后
	first := this.head.next
	node.next = first
	first.prev = node
	this.head.next = node
	node.prev = this.head
}

func (this *LRUCache) removeTail() *Node {
	ret := this.tail.prev
	retPrev := ret.prev
	retPrev.next = this.tail
	this.tail.prev = retPrev
	return ret
}

func (this *LRUCache) addToHead(node *Node) {
	first := this.head.next
	this.head.next = node
	node.next = first
	first.prev = node
	node.prev = this.head
}

func (this *LRUCache) Get(key int) int {
	if node, exist := this.cache[key]; exist {
		// 调整队列，把最近访问的元素放到最开始
		this.moveToHead(node)
		return node.value
	}
	return -1
}

func (this *LRUCache) Put(key int, value int) {
	if node, exist := this.cache[key]; exist {
		node.value = value
		this.moveToHead(node)
		return
	}
	// 创建节点
	node := &Node{key: key, value: value}
	// 判断是否超过限额
	if len(this.cache) >= this.capacity {
		// 淘汰最后一个节点
		tail := this.removeTail()
		delete(this.cache, tail.key)
	}
	// 添加节点，并且保证节点在队头
	this.cache[key] = node
	this.addToHead(node)
}

/**
 * Your LRUCache object will be instantiated and called as such:
 * obj := Constructor(capacity);
 * param_1 := obj.Get(key);
 * obj.Put(key,value);
 */
