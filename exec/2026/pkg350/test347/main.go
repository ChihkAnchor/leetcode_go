package main

import (
	"container/heap"
	"fmt"
)

/**
给你一个整数数组 nums 和一个整数 k ，请你返回其中出现频率前 k 高的元素。你可以按 任意顺序 返回答案。

示例 1：
输入：nums = [1,1,1,2,2,3], k = 2
输出：[1,2]
*/

func main() {
	nums := []int{1, 1, 1, 2, 2, 3}
	k := 2
	fmt.Println(topKFrequent(nums, k)) // 输出: [1 2] 或 [2 1]
}

func topKFrequent(nums []int, k int) []int {
	freqMap := make(map[int]int, 0)
	for _, num := range nums {
		freqMap[num] = freqMap[num] + 1
	}

	// 对统计的频率进行比较
	iheap := &Iheap{}
	heap.Init(iheap)
	for key, value := range freqMap {
		if iheap.Len() < k {
			heap.Push(iheap, Item{value: key, count: value})
		} else if (*iheap)[0].count < value {
			heap.Pop(iheap)
			heap.Push(iheap, Item{value: key, count: value})
		}
	}

	result := make([]int, 0)
	for i := 0; i < k; i++ {
		pop := heap.Pop(iheap)
		result = append(result, pop.(Item).value)
	}
	return result
}

type Item struct {
	value int
	count int
}
type Iheap []Item

func (i Iheap) Len() int           { return len(i) }
func (i Iheap) Less(a, b int) bool { return i[a].count < i[b].count }
func (i Iheap) Swap(a, b int)      { i[a], i[b] = i[b], i[a] }
func (i *Iheap) Push(any interface{}) {
	*i = append(*i, any.(Item))
}
func (i *Iheap) Pop() interface{} {
	n := len(*i)
	tmp := (*i)[n-1]
	*i = (*i)[0 : n-1]
	return tmp
}
