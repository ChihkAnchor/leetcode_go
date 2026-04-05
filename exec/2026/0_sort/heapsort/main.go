package main

import "fmt"

func main() {
	nums := []int{4, 3, 1, 123, 43, 5, 2}
	heapSort(nums)
	fmt.Println(nums)
}

func heapSort(nums []int) {
	if len(nums) <= 1 {
		return
	}
	// 建堆
	for i := (len(nums) - 1) / 2; i >= 0; i-- {
		heapify(nums, i, len(nums))
	}
	// 将第一个pos数字移动到后面
	for i := len(nums) - 1; i > 0; i-- {
		nums[0], nums[i] = nums[i], nums[0]
		heapify(nums, 0, i)
	}
}

func heapify(nums []int, start, end int) {
	largest := start
	left := 2*start + 1
	right := 2*start + 2

	if left < end && nums[largest] < nums[left] {
		largest = left
	}
	if right < end && nums[largest] < nums[right] {
		largest = right
	}

	if largest != start {
		// 父节点与子节点交换值，然后进行下一轮递归
		nums[start], nums[largest] = nums[largest], nums[start]
		heapify(nums, largest, end)
	}
}
