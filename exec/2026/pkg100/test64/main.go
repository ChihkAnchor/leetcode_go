package main

import "fmt"

/**
给定一个包含非负整数的 m x n 网格 grid ，请找出一条从左上角到右下角的路径，使得路径上的数字总和为最小。

说明：每次只能向下或者向右移动一步。

输入：grid = [[1,3,1],[1,5,1],[4,2,1]]
输出：7
解释：因为路径 1→3→1→1→1 的总和最小。

*/

func main() {
	//grid := [][]int{
	//	[]int{1, 3, 1},
	//	[]int{1, 5, 1},
	//	[]int{4, 2, 1},
	//}
	grid := [][]int{
		[]int{1},
	}
	sum := minPathSum(grid)
	fmt.Println(sum)
}

/**
状态转移方程
dp[i][j] = min(dp[i-1][j], dp[i][j-1]) + grid[i][j]
*/

func minPathSum(grid [][]int) int {
	row, col := len(grid), len(grid[0])
	dp := make([][]int, row)
	for i := 0; i < row; i++ {
		dp[i] = make([]int, col)
	}
	// 根据状态转移方程，填补所有的格子，初始化 第一行的所有元素，和第一列的所有元素，这样不需要额外考虑越界的问题
	sum := 0
	for i := 0; i < row; i++ {
		sum = sum + grid[i][0]
		dp[i][0] = sum
	}
	sum = 0
	for i := 0; i < col; i++ {
		sum = sum + grid[0][i]
		dp[0][i] = sum
	}
	for i := 1; i < row; i++ {
		for j := 1; j < col; j++ {
			dp[i][j] = mymin(dp[i-1][j], dp[i][j-1]) + grid[i][j]
		}
	}
	return dp[row-1][col-1]
}

func mymin(x, y int) int {
	if x < y {
		return x
	}
	return y
}
