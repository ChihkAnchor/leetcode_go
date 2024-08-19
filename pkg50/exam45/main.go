package main

import (
	"fmt"
	"math"
)

/**
给定一个长度为 n 的 0 索引整数数组 nums。初始位置为 nums[0]。
每个元素 nums[i] 表示从索引 i 向前跳转的最大长度。换句话说，如果你在 nums[i] 处，你可以跳转到任意 nums[i + j] 处:
0 <= j <= nums[i]
i + j < n
返回到达 nums[n - 1] 的最小跳跃次数。生成的测试用例可以到达 nums[n - 1]。
*/

func main() {
	// nums := []int{1, 2, 0, 1}
	// nums := []int{2, 3, 0, 1, 4}
	nums := []int{2, 3, 1, 1, 4}
	i := jump(nums)
	fmt.Println(i)
}

func jump(nums []int) int {
	// 初始化一个dp数组，表示跳到对应节点需要最短的跳数
	length := len(nums)
	dp := make([]int, length)
	dp[0] = 0
	for i := 1; i < length; i++ {
		dp[i] = math.MaxInt
	}

	// 从左到右优化最短跳数
	for i := 0; i < length; i++ {
		jumpDelta := nums[i]
		for j := 1; j <= jumpDelta; j++ {
			if i+j < length && dp[i]+1 < dp[i+j] {
				dp[i+j] = dp[i] + 1
			}
		}
	}
	return dp[length-1]
}
