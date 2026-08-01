package main

import "fmt"

func main() {
	nums := []int{7, 7, 7, 7, 7}
	// nums := []int{10, 9, 2, 5, 3, 7, 101, 18}
	lis := lengthOfLIS(nums)
	fmt.Println(lis)
}

func lengthOfLIS(nums []int) int {
	// dp[i] 表示第i个元数结尾的最长递增子序列的个数
	dp := make([]int, len(nums))
	for i := 0; i < len(nums); i++ {
		// 每个数的最长递增子序列最小都为1，因为这个元素本身就是一个子序列
		dp[i] = 1
		for j := 0; j < i; j++ {
			if nums[i] > nums[j] {
				// i可以放在j后面构成新的子序列
				dp[i] = max(dp[i], dp[j]+1)
			}
		}
	}
	return dp[len(nums)-1]
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
