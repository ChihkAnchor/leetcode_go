package main

import "fmt"

func main() {
	nums := []int{4, 3, 1, 123, 43, 5, 2}
	heapSort(nums)
	fmt.Println(nums)
}

func heapSort(nums []int) {
	length := len(nums)
	if length <= 1 {
		return
	}
	// 建堆
	for i := length/2 - 1; i >= 0; i-- {
		heapify(nums, i, length)
	}
	// 将第一个pos数字移动到后面
	for i := length - 1; i > 0; i-- {
		nums[0], nums[i] = nums[i], nums[0]
		heapify(nums, 0, i)
	}
}

func heapify(nums []int, cur, border int) {
	largest := cur
	left := cur*2 + 1
	right := cur*2 + 2
	if left < border && nums[largest] < nums[left] {
		largest = left
	}
	if right < border && nums[largest] < nums[right] {
		largest = right
	}
	if largest != cur {
		nums[cur], nums[largest] = nums[largest], nums[cur]
		heapify(nums, largest, border)
	}
}
