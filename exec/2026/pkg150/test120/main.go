package main

import "fmt"

/*
120. 三角形最小路径和
给定一个三角形 triangle ，找出自顶向下的最小路径和。

每一步只能移动到下一行中相邻的结点上。相邻的结点 在这里指的是 下标 与 上一层结点下标 相同或者等于 上一层结点下标 + 1 的两个结点。
也就是说，如果正位于当前行的下标 i ，那么下一步可以移动到下一行的下标 i 或 i + 1 。

示例 1：

输入：triangle = [[2],[3,4],[6,5,7],[4,1,8,3]]
输出：11
解释：如下面简图所示：
   2
  3 4
 6 5 7
4 1 8 3
自顶向下的最小路径和为 11（即，2 + 3 + 5 + 1 = 11）。

2
3 4
6 5 7
4 1 8 3
*/

func main() {
	triangle := [][]int{
		[]int{2},
		[]int{3, 4},
		[]int{5, 6, 7},
		[]int{4, 1, 8, 3},
	}
	total := minimumTotal(triangle)
	fmt.Println(total)
}

/**
动态规划
正向：从上往下计算：dp[i+1][j] = min(dp[i][j], dp[i][j-1])+triangle[i+1][j]， 但是这样需要判断上一层j或者j-1是否会越界
*/

func minimumTotal(triangle [][]int) int {
	dp := make([][]int, len(triangle))
	for i := 0; i < len(triangle); i++ {
		dp[i] = make([]int, i+1)
	}
	dp[0][0] = triangle[0][0]

	// 构建状态转移方程
	for i := 1; i < len(triangle); i++ {
		for j := 0; j < i+1; j++ {
			// 判断上一层的边界，防止越界
			if j-1 < 0 {
				dp[i][j] = dp[i-1][j] + triangle[i][j]
				continue
			}
			if j >= i {
				dp[i][j] = dp[i-1][j-1] + triangle[i][j]
				continue
			}
			dp[i][j] = mymin(dp[i-1][j-1], dp[i-1][j]) + triangle[i][j]
		}
	}

	row := len(triangle) - 1
	ret := dp[row][0]
	for i := 0; i < len(triangle); i++ {
		ret = mymin(ret, dp[row][i])
	}
	return ret
}

func mymin(x, y int) int {
	if x < y {
		return x
	}
	return y
}
