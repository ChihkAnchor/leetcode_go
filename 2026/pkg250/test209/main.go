package main

import "fmt"

/**
给定一个含有 n 个正整数的数组和一个正整数 target 。

找出该数组中满足其总和大于等于 target 的长度最小的 子数组 [numsl, numsl+1, ..., numsr-1, numsr] ，并返回其长度。如果不存在符合条件的子数组，返回 0 。

输入：target = 7, nums = [2,3,1,2,4,3]
输出：2
解释：子数组 [4,3] 是该条件下的长度最小的子数组。

*/

func main() {
	target := 213
	nums := []int{12, 28, 83, 4, 25, 26, 25, 2, 25, 25, 25, 12}
	// nums := []int{2, 3, 1, 2, 4, 3}
	ret := minSubArrayLen(target, nums)
	fmt.Println(nums)
	fmt.Println(ret)
}

/*
*
这种方法理解错题意了，是找顺序不变的子数组
*/
func minSubArrayLen(target int, nums []int) int {
	// 首先应该对数组进行排序，从大到小，然后从第一个进行累加，直到最后一个，如果到末尾还没有大于target返回0
	sort(nums, 0, len(nums)-1)
	sum := 0
	for i := 0; i < len(nums); i++ {
		sum += nums[i]
		if sum >= target {
			return i + 1
		}
	}
	return 0
}

func sort(nums []int, left, right int) {
	// 快速排序, 从大到小
	if left >= right {
		return
	}
	pivot := nums[left]
	// 寻找pivot的合适位置
	l, r := left, right
	for left < right {
		for left < right && nums[right] < pivot {
			right--
		}
		// 此时right不符合右边都比pivot小
		nums[left] = nums[right]
		for left < right && nums[left] >= pivot {
			left++
		}
		// 此时left不符合左边比pivot大
		nums[right] = nums[left]
	}
	nums[left] = pivot
	sort(nums, l, left-1)
	sort(nums, right+1, r)
}
