package main

import "fmt"

/**
给你一个由 '1'（陆地）和 '0'（水）组成的的二维网格，请你计算网格中岛屿的数量。

岛屿总是被水包围，并且每座岛屿只能由水平方向和/或竖直方向上相邻的陆地连接形成。

此外，你可以假设该网格的四条边均被水包围。

*/

func main() {
	grid := [][]byte{
		{'1', '1', '1', '1', '0'},
		{'1', '1', '0', '1', '0'},
		{'1', '1', '0', '0', '0'},
		{'0', '0', '0', '0', '0'},

		//{'1', '1', '0', '0', '0'},
		//{'1', '1', '0', '0', '0'},
		//{'0', '0', '1', '0', '0'},
		//{'0', '0', '0', '1', '1'},
	}

	islands := numIslands(grid)
	fmt.Println(islands)
}

func numIslands(grid [][]byte) int {
	row := len(grid)
	col := len(grid[0])
	cnt := 0
	for i := 0; i < row; i++ {
		for j := 0; j < col; j++ {
			if grid[i][j] == '0' {
				continue
			}
			cnt++
			markIsland(grid, i, j, row, col)
		}
	}
	return cnt
}

func markIsland(grid [][]byte, x, y int, row, col int) {
	dirs := [][]int{
		{1, 0},
		{-1, 0},
		{0, 1},
		{0, -1},
	}
	grid[x][y] = '0'
	for _, dir := range dirs {
		newx, newy := x+dir[0], y+dir[1]
		if newx < 0 || newx >= row || newy < 0 || newy >= col || grid[newx][newy] == '0' {
			continue
		}
		markIsland(grid, newx, newy, row, col)
	}
}
