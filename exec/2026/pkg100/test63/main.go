package main

import "fmt"

/**
给定一个 m x n 的整数数组 grid。一个机器人初始位于 左上角（即 grid[0][0]）。机器人尝试移动到 右下角（即 grid[m - 1][n - 1]）。机器人每次只能向下或者向右移动一步。

网格中的障碍物和空位置分别用 1 和 0 来表示。机器人的移动路径中不能包含 任何 有障碍物的方格。

返回机器人能够到达右下角的不同路径数量。

测试用例保证答案小于等于 2 * 109。
*/

func main() {
	//obstacleGrid := [][]int{
	//	{0, 0, 0},
	//	{0, 1, 0},
	//	{0, 0, 0},
	//}
	obstacleGrid := [][]int{
		{0, 1, 0, 0},
	}
	ans := uniquePathsWithObstacles(obstacleGrid)
	fmt.Println(ans)
}

func uniquePathsWithObstacles(obstacleGrid [][]int) int {
	// 使用动态规划， dp[i][j] = dp[i][j-1] + dp[i-1][j]
	// 初始化条件：第一行和第一列 如果没有障碍初始化为1，如果有障碍初始化为0
	row, col := len(obstacleGrid), len(obstacleGrid[0])
	if row == 0 || col == 0 {
		return 0
	}
	if obstacleGrid[0][0] == 1 {
		return 0
	}
	dp := make([][]int, row)
	for i := 0; i < row; i++ {
		dp[i] = make([]int, col)
	}
	// 初始化动态规划数组
	blocked := false
	for i := 0; i < row; i++ {
		// 第一列
		if obstacleGrid[i][0] == 1 || blocked {
			blocked = true
			dp[i][0] = 0
		} else {
			dp[i][0] = 1
		}
	}
	blocked = false
	for i := 0; i < col; i++ {
		// 第一列
		if obstacleGrid[0][i] == 1 || blocked {
			blocked = true
			dp[0][i] = 0
		} else {
			dp[0][i] = 1
		}
	}

	for i := 1; i < row; i++ {
		for j := 1; j < col; j++ {
			if obstacleGrid[i][j] == 1 {
				// 该位置有障碍物，不可达
				dp[i][j] = 0
			} else {
				dp[i][j] = dp[i-1][j] + dp[i][j-1]
			}
		}
	}
	return dp[row-1][col-1]
}
