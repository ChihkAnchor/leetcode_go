package main

import (
	"fmt"
	"math"
	"sync"
)

/**
设计一个支持 push ，pop ，top 操作，并能在常数时间内检索到最小元素的栈。
实现 MinStack 类:
MinStack() 初始化堆栈对象。
void push(int val) 将元素val推入堆栈。
void pop() 删除堆栈顶部的元素。
int top() 获取堆栈顶部的元素。
int getMin() 获取堆栈中的最小元素。
*/

func main() {
	minStack := Constructor()
	minStack.Push(-2)
	minStack.Push(0)
	minStack.Push(-3)
	getMin := minStack.GetMin()
	fmt.Println(getMin)
	minStack.Pop()
	top := minStack.Top()
	fmt.Println(top)
	getMin1 := minStack.GetMin()
	fmt.Println(getMin1)
}

type MinStack struct {
	sync.RWMutex
	minimum int
	values  []int
	length  int
}

func Constructor() MinStack {
	return MinStack{
		RWMutex: sync.RWMutex{},
		minimum: math.MaxInt,
		values:  make([]int, 0),
		length:  0,
	}
}

func (this *MinStack) Push(val int) {
	// 加入数据，更新minimum值
	this.Lock()
	defer this.Unlock()
	this.values = append(this.values, val)
	this.length = len(this.values)
	if val < this.minimum {
		this.minimum = val
	}
}

func (this *MinStack) Pop() {
	if this.length == 0 {
		panic("can not top an empty stack")
	}
	this.Lock()
	defer this.Unlock()

	// 获取栈顶元素，缩容栈，更新length，更新minimum
	this.length--
	this.values = this.values[0:this.length]
	// 更新minimum
	this.minimum = math.MaxInt
	for i := 0; i < len(this.values); i++ {
		if this.values[i] < this.minimum {
			this.minimum = this.values[i]
		}
	}
}

func (this *MinStack) Top() int {
	if this.length == 0 {
		panic("can not top an empty stack")
	}
	this.RLock()
	defer this.RUnlock()
	return this.values[this.length-1]
}

func (this *MinStack) GetMin() int {
	this.RLock()
	defer this.RUnlock()
	if len(this.values) == 0 {
		return math.MinInt
	}
	return this.minimum
}

/**
 * Your MinStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(val);
 * obj.Pop();
 * param_3 := obj.Top();
 * param_4 := obj.GetMin();
 */
