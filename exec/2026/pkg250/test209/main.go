package main

import (
	"fmt"
	"math"
)

/**
给定一个含有 n 个正整数的数组和一个正整数 target 。

找出该数组中满足其总和大于等于 target 的长度最小的 子数组 [numsl, numsl+1, ..., numsr-1, numsr] ，并返回其长度。如果不存在符合条件的子数组，返回 0 。

输入：target = 7, nums = [2,3,1,2,4,3]
输出：2
解释：子数组 [4,3] 是该条件下的长度最小的子数组。

*/

func main() {
	//target := 213
	//nums := []int{12, 28, 83, 4, 25, 26, 25, 2, 25, 25, 25, 12}
	nums := []int{2, 3, 1, 2, 4, 3}
	target := 7
	ret := minSubArrayLen(target, nums)
	fmt.Println(nums)
	fmt.Println(ret)
}

func minSubArrayLen(target int, nums []int) int {
	length := len(nums)
	if length == 0 {
		return 0
	}
	l, r := 0, 0
	result := math.MaxInt
	total := 0

	for r < length {
		total += nums[r]
		// total大于目标，收缩左指针
		for total >= target {
			result = min(result, r-l+1)
			total -= nums[l]
			l++
		}
		r++
	}
	if result == math.MaxInt {
		return 0
	}
	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
