package main

import "fmt"

/**
在给定的 m x n 网格 grid 中，每个单元格可以有以下三个值之一：
值 0 代表空单元格；
值 1 代表新鲜橘子；
值 2 代表腐烂的橘子。
每分钟，腐烂的橘子 周围 4 个方向上相邻 的新鲜橘子都会腐烂。
返回 直到单元格中没有新鲜橘子为止所必须经过的最小分钟数。如果不可能，返回 -1 。
*/

func main() {
	// grid := [][]int{
	// 	{0, 2},
	// }
	grid := [][]int{
		{2, 1, 1},
		{1, 1, 0},
		{0, 1, 1},
	}
	ret := orangesRotting1(grid)
	fmt.Println(ret)
}

func orangesRotting(grid [][]int) int {
	type Point struct{ x, y int }
	m, n := len(grid), len(grid[0])

	queue := []Point{}
	fresh := 0

	// 统计新鲜橘子数量，初始化腐烂橘子队列
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == 2 {
				queue = append(queue, Point{i, j})
			} else if grid[i][j] == 1 {
				fresh++
			}
		}
	}

	// 方向数组
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	minutes := 0
	for len(queue) > 0 && fresh > 0 {
		sz := len(queue)
		for k := 0; k < sz; k++ {
			p := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				nx, ny := p.x+d[0], p.y+d[1]
				if nx >= 0 && ny >= 0 && nx < m && ny < n && grid[nx][ny] == 1 {
					grid[nx][ny] = 2
					fresh--
					queue = append(queue, Point{nx, ny})
				}
			}
		}
		minutes++
	}

	if fresh > 0 {
		return -1
	}
	return minutes
}
