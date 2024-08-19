package main

import "fmt"

/**
给你一个非负整数数组 nums ，你最初位于数组的 第一个下标 。数组中的每个元素代表你在该位置可以跳跃的最大长度。

判断你是否能够到达最后一个下标，如果可以，返回 true ；否则，返回 false 。
*/

func main() {
	nums := []int{0}
	// nums := []int{0, 2, 3}
	// nums := []int{3, 2, 1, 0, 4}
	// nums := []int{2, 3, 1, 1, 4}
	jump := canJump(nums)
	fmt.Println(jump)
}

func canJump(nums []int) bool {
	// 声明dp数组用于表示是否可以跳到该节点，本质是个染色问题
	length := len(nums)
	dp := make([]int, length)
	if nums[0] != 0 {
		dp[0] = 1
	}
	if nums[0] == 0 && length == 1 {
		dp[0] = 1
	}

	for i := 0; i < length; i++ {
		// 首先确保可以跳跃至当前位置
		if dp[i] == 0 {
			continue
		}
		jumpDelta := nums[i]
		for j := 1; j <= jumpDelta; j++ {
			if j+i < length {
				dp[i+j] = 1
			}
		}
	}
	return dp[length-1] == 1
}
