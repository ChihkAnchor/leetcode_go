package main

import "fmt"

/**
给你一个整数数组 nums，有一个大小为 k 的滑动窗口从数组的最左侧移动到数组的最右侧。你只可以看到在滑动窗口内的 k 个数字。滑动窗口每次只向右移动一位。

返回 滑动窗口中的最大值 。
*/

func main() {
	nums := []int{1}
	// nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 1
	// k := 3
	ret := maxSlidingWindow(nums, k)
	fmt.Println(ret)
}

func maxSlidingWindow(nums []int, k int) []int {
	ret := make([]int, 0)

	// 外层循环，将滑动窗口向前移动
	for i := 0; i <= len(nums)-k; i++ {
		// 内层循环寻找最大值
		left := i
		right := i + k - 1
		tmpMax := findMax(nums, left, right)
		ret = append(ret, tmpMax)
	}
	return ret
}

func findMax(nums []int, left, right int) int {
	ret := nums[left]
	for i := left + 1; i <= right; i++ {
		if nums[i] > ret {
			ret = nums[i]
		}
	}
	return ret
}
