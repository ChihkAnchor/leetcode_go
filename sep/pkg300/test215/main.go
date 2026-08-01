package main

import "fmt"

func main() {
	// nums := []int{2, 1}
	nums := []int{3, 2, 3, 1, 2, 4, 5, 5, 6}
	largest := findKthLargest(nums, 4)
	fmt.Println(largest)
}

func findKthLargest(nums []int, k int) int {
	// 从左到右，从右到左，找到目标位置的合理位置，知道这个位置为k
	pos := findPos(0, len(nums)-1, nums, k)
	return pos
}

func findPos(left, right int, nums []int, k int) int {
	opnum := nums[left]
	start := left
	end := right
	for left < right {
		// 从大到小排序
		for left < right && nums[right] < opnum {
			right--
		}
		for left < right && nums[left] >= opnum {
			left++
		}
		if left < right {
			nums[left], nums[right] = nums[right], nums[left]
		}
	}
	nums[left], nums[start] = nums[start], nums[left]
	if left == k-1 {
		return nums[left]
	}
	if left < k-1 {
		// 说明k在右边
		return findPos(left+1, end, nums, k)
	}
	// 遍历左边的数组
	return findPos(start, left-1, nums, k)
}
