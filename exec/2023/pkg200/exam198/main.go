package main

import (
	"fmt"
)

/**
你是一个专业的小偷，计划偷窃沿街的房屋。每间房内都藏有一定的现金，影响你偷窃的唯一制约因素就是相邻的房屋装有相互连通的防盗系统，如果两间相邻的房屋在同一晚上被小偷闯入，系统会自动报警。
给定一个代表每个房屋存放金额的非负整数数组，计算你 不触动警报装置的情况下 ，一夜之内能够偷窃到的最高金额。
*/

func main() {
	nums := []int{1, 2, 3, 1}
	// nums := []int{2, 7, 9, 3, 1}
	// nums := []int{2, 1, 1, 2}
	r := rob(nums)
	fmt.Println(r)
}

func rob(nums []int) int {
	n := len(nums)
	if n == 1 {
		return nums[0]
	} else if n == 2 {
		if nums[0] > nums[1] {
			return nums[0]
		} else {
			return nums[1]
		}
	}

	// dp是个二维数组，分别代表不偷、偷两种情况下的值
	dp := make([][]int, 2)
	dp0 := make([]int, n)
	dp1 := make([]int, n)
	dp[0] = dp0
	dp[1] = dp1
	// 初始化
	// 不偷第一间房子
	dp[0][0] = 0
	// 不偷第二间房子
	dp[0][1] = nums[0]
	// 偷第一间房子
	dp[1][0] = nums[0]
	// 偷第二间房子
	dp[1][1] = nums[1]

	for i := 2; i < len(nums); i++ {
		// dp 要不选择偷，要不选择不偷，这两个取最大值
		// 不偷的情况，就是上一次的【偷或者不偷】的最大值
		dp[0][i] = maxInt(dp[0][i-1], dp[1][i-1])
		// 偷的情况下，上一次没有偷的情况下加上本次的金额
		dp[1][i] = dp[0][i-1] + nums[i]
	}

	return maxInt(dp[0][n-1], dp[1][n-1])
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
