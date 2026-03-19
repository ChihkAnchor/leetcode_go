package main

import "fmt"

/**
给你一个整数数组 nums 和一个整数 k ，请你统计并返回 该数组中和为 k 的子数组的个数 。
子数组是数组中元素的连续非空序列。

示例 1：
输入：nums = [1,1,1], k = 2
输出：2

示例 2：
输入：nums = [1,2,3], k = 3
输出：2
*/

func main() {
	nums := []int{1, 2, 3}
	ret := subarraySum(nums, 3)
	fmt.Println(ret)
}

func subarraySum(nums []int, k int) int {
	// 用滑动窗口
	length := len(nums)
	ret := 0
	windowsum := 0
	left, right := 0, 0
	for left <= right && right < length {
		if right == length-1 {
			if windowsum > k {
				windowsum -= nums[left]
				left++
				continue
			}
			if windowsum == k {
				ret++
				break
			}
		}
		windowsum += nums[right]
		// 判断当前窗口总和与k的大小
		if windowsum == k {
			ret++
			windowsum -= nums[left]
			left++
		} else if windowsum > k {
			// 当前窗口和大于目标值，左指标向前
			windowsum -= nums[left]
			left++
			if right == length-1 {
				continue
			}
		} else {
			// 当前窗口和小于目标值，右指针继续向前
		}

		right++
	}
	return ret
}
