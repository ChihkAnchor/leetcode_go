package main

import "fmt"

func main() {
	nums := []int{4, 2, 3, 6, 78, 23, 31, 2, 234, 12, 45}
	quickSort(nums, 0, len(nums)-1)
	fmt.Println(nums)
}

func quickSort(nums []int, start, end int) {
	if start >= end {
		return
	}
	pivot := partition(nums, start, end)
	quickSort(nums, start, pivot-1)
	quickSort(nums, pivot+1, end)
}

func partition(nums []int, start, end int) (pivot int) {
	// 确定最左边的是目标，从大到小排序，目标左边的都比target大，目标右边的都比target小
	target := nums[start]
	l, r := start, end
	for l < r {
		for l < r && nums[r] < target {
			r--
		}
		for l < r && nums[l] >= target {
			l++
		}
		if l < r {
			nums[l], nums[r] = nums[r], nums[l]
		}
	}
	nums[start], nums[l] = nums[l], nums[start]
	return l
}
