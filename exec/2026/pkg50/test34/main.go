package main

import "fmt"

/*
给你一个按照非递减顺序排列的整数数组 nums，和一个目标值 target。请你找出给定目标值在数组中的开始位置和结束位置。
如果数组中不存在目标值 target，返回 [-1, -1]。
你必须设计并实现时间复杂度为 O(log n) 的算法解决此问题。

示例 1：
输入：nums = [5,7,7,8,8,10], target = 8
输出：[3,4]
*/

func main() {
	nums := []int{2, 2}
	target := 1
	r := searchRange(nums, target)
	fmt.Println(r)
}

func searchRange(nums []int, target int) []int {
	if len(nums) == 0 {
		return []int{-1, -1}
	}
	// 二分查找
	idx := binarySearch(nums, 0, len(nums)-1, target)
	if idx < 0 || idx >= len(nums) || nums[idx] != target {
		return []int{-1, -1}
	}
	// 寻找范围
	left, right := idx, idx
	for i := idx - 1; i >= 0; i-- {
		if nums[i] != target {
			break
		}
		left = i
	}
	for i := idx + 1; i < len(nums); i++ {
		if nums[i] != target {
			break
		}
		right = i
	}
	return []int{left, right}
}

func binarySearch(nums []int, start, end, target int) (idx int) {
	if start >= end {
		return start
	}
	mid := (start + end) / 2
	if nums[mid] == target {
		return mid
	} else if nums[mid] > target {
		// 从左边寻找
		return binarySearch(nums, start, mid-1, target)
	} else {
		return binarySearch(nums, mid+1, end, target)
	}
}
