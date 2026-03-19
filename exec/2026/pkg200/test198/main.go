package main

import "fmt"

/**
你是一个专业的小偷，计划偷窃沿街的房屋。每间房内都藏有一定的现金，影响你偷窃的唯一制约因素就是相邻的房屋装有相互连通的防盗系统，如果两间相邻的房屋在同一晚上被小偷闯入，系统会自动报警。
给定一个代表每个房屋存放金额的非负整数数组，计算你 不触动警报装置的情况下 ，一夜之内能够偷窃到的最高金额。

示例 1：
输入：[1,2,3,1]
输出：4
解释：偷窃 1 号房屋 (金额 = 1) ，然后偷窃 3 号房屋 (金额 = 3)。
     偷窃到的最高金额 = 1 + 3 = 4 。

示例 2：
输入：[2,7,9,3,1]
输出：12
解释：偷窃 1 号房屋 (金额 = 2), 偷窃 3 号房屋 (金额 = 9)，接着偷窃 5 号房屋 (金额 = 1)。
     偷窃到的最高金额 = 2 + 9 + 1 = 12 。
*/

func main() {
	nums := []int{2, 7, 9, 3, 1}
	//nums := []int{1, 2, 3, 1}
	ret := rob(nums)
	fmt.Println(ret)
}

func rob(nums []int) int {
	length := len(nums)
	if length == 0 {
		return 0
	} else if length == 1 {
		return nums[0]
	}
	// dp数组，第一行表示不偷当前房子，能获取到的金额，第二行表示偷当前房子能获取到的金额
	dp := make([][]int, 2)
	dp[0] = make([]int, length)
	dp[1] = make([]int, length)
	dp[0][0] = 0
	dp[1][0] = nums[0]
	for i := 1; i < length; i++ {
		// 不偷第i个房子的金额
		dp[0][i] = max(dp[0][i-1], dp[1][i-1])
		dp[1][i] = dp[0][i-1] + nums[i]
	}
	if dp[0][length-1] > dp[1][length-1] {
		return dp[0][length-1]
	}
	return dp[1][length-1]
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
