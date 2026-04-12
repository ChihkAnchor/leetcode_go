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
	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}
}

func (this *LRUCache) Get(key int) int {
	if node, exist := this.cache[key]; exist {
		ret := node.value
		// 调整顺序， 访问过的放在对头
		this.MoveToFront(node)
		return ret
	}
	return -1
}

func (this *LRUCache) Put(key int, value int) {
	if node, exist := this.cache[key]; exist {
		// 更新值
		node.value = value
		this.MoveToFront(node)
		return
	}
	// 缓存中没有给kv，需要将新的kv存入到缓存，存入前判断是否超过容量
	if len(this.cache) == this.capacity {
		// 淘汰队尾元素
		this.RemoveLast()
	}
	node := &Node{
		key:   key,
		value: value,
	}
	// 将node加入到对头
	previousFirst := this.head.next
	previousFirst.prev = node
	node.next = previousFirst
	this.head.next = node
	node.prev = this.head
	this.cache[key] = node
}

func (this *LRUCache) RemoveLast() {
	lastNode := this.tail.prev
	if lastNode == this.head {
		return
	}
	lastNode.prev.next = this.tail
	this.tail.prev = lastNode.prev
	delete(this.cache, lastNode.key)
}

func (this *LRUCache) MoveToFront(node *Node) {
	curPrev := node.prev
	curNext := node.next
	curPrev.next = curNext
	curNext.prev = curPrev
	headNext := this.head.next
	node.next = headNext
	this.head.next = node
	headNext.prev = node
	node.prev = this.head
}

/**
 * Your LRUCache object will be instantiated and called as such:
 * obj := Constructor(capacity);
 * param_1 := obj.Get(key);
 * obj.Put(key,value);
 */
