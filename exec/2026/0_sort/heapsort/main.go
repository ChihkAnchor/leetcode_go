package main

import "fmt"

func main() {
	nums := []int{4, 3, 1, 123, 43, 5, 2}
	heapSort(nums)
	fmt.Println(nums)
}

func heapSort(nums []int) {
	// 建堆
	length := len(nums)
	for i := (length - 1) / 2; i >= 0; i-- {
		heapify(nums, length, i)
	}
	for i := length - 1; i > 0; i-- {
		nums[0], nums[i] = nums[i], nums[0]
		heapify(nums, i, 0)
	}
}

func heapify(nums []int, n, i int) {
	largest := i
	l := 2*i + 1
	r := 2*i + 2

	if l < n && nums[l] > nums[largest] {
		largest = l
	}
	if r < n && nums[r] > nums[largest] {
		largest = r
	}
	if largest != i {
		nums[largest], nums[i] = nums[i], nums[largest]
		heapify(nums, n, largest)
	}
}
