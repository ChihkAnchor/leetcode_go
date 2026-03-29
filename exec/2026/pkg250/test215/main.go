package main

import "fmt"

/**
给定整数数组 nums 和整数 k，请返回数组中第 k 个最大的元素。

请注意，你需要找的是数组排序后的第 k 个最大的元素，而不是第 k 个不同的元素。

你必须设计并实现时间复杂度为 O(n) 的算法解决此问题。

*/

func main() {
	nums := []int{3, 2, 1, 5, 6, 4}
	largest := findKthLargest(nums, 2)
	fmt.Println(largest)
}

func findKthLargest(nums []int, k int) int {
	quickSearch(nums, 0, len(nums)-1, k)
	return nums[k-1]
}

func quickSearch(nums []int, start, end, k int) {
	pivot := partition(nums, start, end)
	if pivot == k-1 {
		return
	}
	if pivot < k-1 {
		// 说明目标值在右边
		quickSearch(nums, pivot+1, end, k)
	}
	if pivot > k-1 {
		//说明目标值在左边
		quickSearch(nums, start, pivot-1, k)
	}
}

func partition(nums []int, start, end int) int {
	// 找到一个目标点，目标点左边都是比其大的值，右边是比其小的值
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
