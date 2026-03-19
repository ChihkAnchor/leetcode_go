package main

/**
在给定的 m x n 网格 grid 中，每个单元格可以有以下三个值之一：
值 0 代表空单元格；
值 1 代表新鲜橘子；
值 2 代表腐烂的橘子。
每分钟，腐烂的橘子 周围 4 个方向上相邻 的新鲜橘子都会腐烂。
返回 直到单元格中没有新鲜橘子为止所必须经过的最小分钟数。如果不可能，返回 -1 。
*/

// 能跑，但超时
func orangesRotting1(grid [][]int) int {
	// 返回-1的场景：前一分钟和后一分钟新鲜橘子数量没有减少
	minutes := 0
	lastBatch := goodOranges(grid)
	for {
		minutes++
		rotting(grid)
		curBatch := goodOranges(grid)
		if curBatch == lastBatch {
			return -1
		}
		if curBatch == 0 {
			break
		}
	}
	return minutes
}

func rotting(grid [][]int) {
	m, n := len(grid), len(grid[0])
	visited := make([][]int, m)
	for i := 0; i < m; i++ {
		visited[i] = make([]int, n)
	}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == 2 && visited[i][j] == 0 {
				visited[i][j] = 1
				// 向上，如果有好橘子，变坏
				if i-1 > 0 && grid[i-1][j] == 1 && visited[i-1][j] == 0 {
					grid[i-1][j] = 2
					visited[i-1][j] = 1
				}
				if j+1 < n && grid[i][j+1] == 1 && visited[i][j+1] == 0 {
					grid[i][j+1] = 2
					visited[i][j+1] = 1
				}
				if i+1 < m && grid[i+1][j] == 1 && visited[i+1][j] == 0 {
					grid[i+1][j] = 2
					visited[i+1][j] = 1
				}
				if j-1 > 0 && grid[i][j-1] == 1 && visited[i][j-1] == 0 {
					grid[i][j-1] = 2
					visited[i][j-1] = 1
				}
			}
		}
	}
}

func goodOranges(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	count := 0
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == 1 {
				count++
			}
		}
	}
	return count
}
