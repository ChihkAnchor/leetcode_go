package main

import "fmt"

/**
给你一个非负整数数组 nums ，你最初位于数组的 第一个下标 。数组中的每个元素代表你在该位置可以跳跃的最大长度。

判断你是否能够到达最后一个下标，如果可以，返回 true ；否则，返回 false 。

示例 1：

输入：nums = [2,3,1,1,4]
输出：true
解释：可以先跳 1 步，从下标 0 到达下标 1, 然后再从下标 1 跳 3 步到达最后一个下标。
*/

func main() {
	nums := []int{3, 2, 1, 0, 4}
	// nums := []int{2, 3, 1, 1, 4}
	jump := canJump(nums)
	fmt.Println(jump)
}

func canJump(nums []int) bool {
	// 声明一个map，表示在某个下标是否可以到达
	canArrived := make(map[int]bool)
	length := len(nums)
	canArrived[0] = true
	for i := 0; i < length; i++ {
		if !canArrived[i] {
			continue
		}
		curStep := nums[i]
		for j := i + 1; j <= i+curStep; j++ {
			if j < length {
				canArrived[j] = true
				if canArrived[length-1] == true {
					return true
				}
			} else {
				break
			}
		}
	}
	return canArrived[length-1]
}
