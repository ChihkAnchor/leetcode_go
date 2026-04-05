package main

import "fmt"

func main() {
	nums := []int{4, 2, 3, 6, 78, 23, 31, 2, 234, 12, 45}
	quickSort(nums, 0, len(nums)-1)
	fmt.Println(nums)
}

func quickSort(nums []int, left, right int) {
	if left >= right {
		return
	}
	mid := partition(nums, left, right)
	quickSort(nums, left, mid-1)
	quickSort(nums, mid+1, right)
}

func partition(nums []int, left, right int) int {
	l, r := left, right
	target := nums[left]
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
	nums[left], nums[l] = nums[l], nums[left]
	return l
}
