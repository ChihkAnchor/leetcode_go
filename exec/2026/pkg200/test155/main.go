package main

/**
设计一个支持 push ，pop ，top 操作，并能在常数时间内检索到最小元素的栈。

实现 MinStack 类:
	MinStack() 初始化堆栈对象。
	void push(int val) 将元素val推入堆栈。
	void pop() 删除堆栈顶部的元素。
	int top() 获取堆栈顶部的元素。
	int getMin() 获取堆栈中的最小元素。

*/

type MinStack struct {
	length   int
	identity []int
	minVal   []int
}

func Constructor() MinStack {
	return MinStack{
		length:   0,
		identity: make([]int, 0),
		minVal:   make([]int, 0),
	}
}

func (this *MinStack) Push(val int) {
	this.identity = append(this.identity, val)
	if this.length == 0 {
		this.minVal = append(this.minVal, val)
		this.length++
		return
	}
	mini := this.minVal[this.length-1]
	if val < mini {
		this.minVal = append(this.minVal, val)
	} else {
		this.minVal = append(this.minVal, mini)
	}
	this.length++
}

func (this *MinStack) Pop() {
	if this.length == 0 {
		return
	}
	this.identity = this.identity[0 : this.length-1]
	this.minVal = this.minVal[0 : this.length-1]
	this.length--
}

func (this *MinStack) Top() int {
	ret := this.identity[this.length-1]
	return ret
}

func (this *MinStack) GetMin() int {
	return this.minVal[this.length-1]
}

/**
 * Your MinStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(val);
 * obj.Pop();
 * param_3 := obj.Top();
 * param_4 := obj.GetMin();
 */
