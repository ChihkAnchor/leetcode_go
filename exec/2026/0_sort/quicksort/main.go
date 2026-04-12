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
	// 找到分界点，然后分别对分界点的左右进行快速排序
	mid := partition(nums, left, right)
	quickSort(nums, left, mid-1)
	quickSort(nums, mid+1, right)
}

func partition(nums []int, left, right int) int {
	pos, pivot := left, nums[left]
	for left < right {
		for left < right && nums[right] > pivot {
			right--
		}
		for left < right && nums[left] <= pivot {
			left++
		}
		if left < right {
			nums[left], nums[right] = nums[right], nums[left]
		}
	}
	nums[left], nums[pos] = nums[pos], nums[left]
	return left
}
