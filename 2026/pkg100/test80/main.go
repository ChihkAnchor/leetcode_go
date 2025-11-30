package main

import "fmt"

/**
给你一个有序数组 nums ，请你 原地 删除重复出现的元素，使得出现次数超过两次的元素只出现两次 ，返回删除后数组的新长度。

不要使用额外的数组空间，你必须在 原地 修改输入数组 并在使用 O(1) 额外空间的条件下完成。
*/

func main() {
	nums := []int{1, 1, 1, 2, 2, 3}
	//nums := []int{0, 0, 1, 1, 1, 1, 2, 3, 3}
	ret := removeDuplicates(nums)
	fmt.Println(ret, nums)
}

func removeDuplicates(nums []int) int {
	dupMap := make(map[int]int, 0)
	nodupIdx := -1
	for i := 0; i < len(nums); i++ {
		cur := nums[i]
		if cnt, exist := dupMap[cur]; !exist || cnt == 1 {
			// 首次出现
			if !exist {
				dupMap[cur] = 1
			} else {
				dupMap[cur] = 2
			}
			nodupIdx++
			nums[nodupIdx] = nums[i]
		}
	}
	return nodupIdx + 1
}
