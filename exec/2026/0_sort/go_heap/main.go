package main

import (
	"container/heap"
	"fmt"
)

/**
自己定义一个堆，使用golang原生的逻辑
*/

type myheap []int

func (mh myheap) Len() int { return len(mh) }

func (mh myheap) Less(i, j int) bool { return mh[i] < mh[j] }

func (mh myheap) Swap(i, j int) { mh[i], mh[j] = mh[j], mh[i] }

func (mh *myheap) Push(i interface{}) {
	*mh = append(*mh, i.(int))
}

func (mh *myheap) Pop() interface{} {
	n := len(*mh)
	ret := (*mh)[n-1]
	*mh = (*mh)[0 : n-1]
	return ret
}

func main() {
	h := &myheap{55, 3}
	heap.Init(h)
	heap.Push(h, 333)
	pop := heap.Pop(h)
	fmt.Println(pop)
	pop = heap.Pop(h)
	fmt.Println(pop)
	pop = heap.Pop(h)
	fmt.Println(pop)

}
