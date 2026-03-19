package main

import "fmt"

/**
给你一个由 '1'（陆地）和 '0'（水）组成的的二维网格，请你计算网格中岛屿的数量。

岛屿总是被水包围，并且每座岛屿只能由水平方向和/或竖直方向上相邻的陆地连接形成。

此外，你可以假设该网格的四条边均被水包围。

*/

func main() {
	grid := [][]byte{
		// {'1', '1', '1', '1', '0'},
		// {'1', '1', '0', '1', '0'},
		// {'1', '1', '0', '0', '0'},
		// {'0', '0', '0', '0', '0'},

		{'1', '1', '0', '0', '0'},
		{'1', '1', '0', '0', '0'},
		{'0', '0', '1', '0', '0'},
		{'0', '0', '0', '1', '1'},
	}

	islands := numIslands(grid)
	fmt.Println(islands)
}

func numIslands(grid [][]byte) int {
	m := len(grid)
	n := len(grid[0])
	ret := 0
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' {
				// 找到一个岛屿的开头，以这个岛屿为中心进行广度遍历
				ret++
				hasReached(grid, i, j)
			}
		}
	}
	return ret
}

func hasReached(grid [][]byte, row, col int) {
	m := len(grid)
	n := len(grid[0])
	if row < 0 || row >= m || col < 0 || col >= n || grid[row][col] == '0' {
		return
	}
	// 已经登录的岛屿置为0，然后沿着上下左右分别尝试登录
	grid[row][col] = '0'
	hasReached(grid, row-1, col)
	hasReached(grid, row, col+1)
	hasReached(grid, row+1, col)
	hasReached(grid, row, col-1)
}
