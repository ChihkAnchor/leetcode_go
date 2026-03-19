package main

import (
	"fmt"
)

/**
给你一个有序数组 nums ，请你 原地 删除重复出现的元素，使得出现次数超过两次的元素只出现两次 ，返回删除后数组的新长度。
不要使用额外的数组空间，你必须在 原地 修改输入数组 并在使用 O(1) 额外空间的条件下完成。
*/

func main() {
	nums := []int{1, 1, 1, 2, 2, 3}
	// nums := []int{0, 0, 1, 1, 1, 1, 2, 3, 3}
	n := removeDuplicates(nums)
	fmt.Println(n)
	fmt.Println(nums)
}

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// 单指针从前往后遍历
	dupMap := make(map[int]int)
	unDupIndex := 0

	for i := 0; i < len(nums); i++ {
		if n, ok := dupMap[nums[i]]; !ok {
			dupMap[nums[i]] = 1
			nums[unDupIndex] = nums[i]
			unDupIndex++
		} else if n < 2 {
			dupMap[nums[i]] = dupMap[nums[i]] + 1
			nums[unDupIndex] = nums[i]
			unDupIndex++
		}
	}
	return unDupIndex
}
