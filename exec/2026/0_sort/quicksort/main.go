package main

import "fmt"

func main() {
	nums := []int{4, 2, 3, 6, 78, 23, 31, 2, 234, 12, 45}
	//nums := []int{5, 2, 2, 8}
	quickSort(nums, 0, len(nums)-1)
	fmt.Println(nums)
}

func quickSort(nums []int, start, end int) {
	if start >= end {
		return
	}
	// 找到某一个临界点，然后分别对临界点左右两边进行排序
	mid := partition(nums, start, end)
	quickSort(nums, start, mid-1)
	quickSort(nums, mid+1, end)
}

func partition(nums []int, start, end int) int {
	l, r := start, end
	target := nums[start]
	for l < r {
		for l < r && nums[r] > target {
			r--
		}
		for l < r && nums[l] <= target {
			l++
		}
		if l < r {
			nums[l], nums[r] = nums[r], nums[l]
		}
	}
	nums[l], nums[start] = nums[start], nums[l]
	return l
}
