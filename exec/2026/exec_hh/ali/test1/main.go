package main

import "fmt"

/*
色块问题：mxn 数组，元素i，代表色块颜色，相邻圆素颜色相同为同一色块，求每个元素1，j相邻不同色块的个数

题目描述拆解
mxn 数组：

	这是一个 m 行 n 列的二维数组（矩阵）。

元素 i 代表色块颜色：

	每个单元格的数字代表一种颜色，比如：
	1 1 2
	3 3 2
	这里的 1、2、3 就是颜色编号。

相邻元素颜色相同为同一色块：

	“相邻”通常指上下左右四个方向。
	如果一组相邻格子的颜色相同（比如全是 1），就视为同一个色块。
	色块可以由多个格子组成（只要连在一起的颜色相同）。

求每个元素 (i, j) 相邻不同色块的个数：

	对于每个格子 (i, j)，你要看它的四个邻居（上、下、左、右）各自属于哪个色块。
	问：这些邻居中，有多少个不同色块（而不是不同颜色）。
	注意，这里的“色块”不是“颜色”，而是通过连通分量判断。
	例如，如果左边和上边都是同一个色块（虽然位置不同，但连通），只算一个。
*/
func main() {
	colorArea := [][]int{
		{1, 3, 2, 2},
		{1, 3, 3, 2},
		{4, 4, 3, 2},
	}
	block := markColorArea(colorArea)
	for _, row := range block {
		fmt.Println(row)
	}
	fmt.Println()
	diffArea := diffColorArea(colorArea)
	for _, row := range diffArea {
		fmt.Println(row)
	}
}

func markColorArea(colorArea [][]int) [][]int {
	// m行n列
	m, n := len(colorArea), len(colorArea[0])
	visited := make([][]int, m)
	for i := 0; i < m; i++ {
		visited[i] = make([]int, n)
	}
	var dfs func([][]int, [][]int, int, int, int)
	dfs = func(colorArea, visited [][]int, i, j, areaid int) {
		visited[i][j] = areaid
		// 定义四个方向
		dirs := [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
		for _, dir := range dirs {
			tmpi, tmpj := i+dir[0], j+dir[1]
			if tmpi >= 0 && tmpj >= 0 && tmpi < m && tmpj < n &&
				visited[tmpi][tmpj] == 0 && colorArea[tmpi][tmpj] == colorArea[i][j] {
				dfs(colorArea, visited, tmpi, tmpj, areaid)
			}
		}
	}
	areaid := 1
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if visited[i][j] == 0 {
				dfs(colorArea, visited, i, j, areaid)
				areaid++
			}
		}
	}
	return visited
}

func diffColorArea(colorArea [][]int) [][]int {
	area := markColorArea(colorArea)
	m, n := len(colorArea), len(colorArea[0])
	ret := make([][]int, m)
	for i := 0; i < m; i++ {
		ret[i] = make([]int, n)
	}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			// 对于每一个元素查看其上下左右是否有不同的色块
			dupMap := make(map[int]bool)
			dupMap[area[i][j]] = true
			dirs := [4][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
			for _, dir := range dirs {
				tmpi, tmpj := i+dir[0], j+dir[1]
				if tmpi >= 0 && tmpj >= 0 && tmpi < m && tmpj < n {
					dupMap[area[tmpi][tmpj]] = true
				}
			}
			ret[i][j] = len(dupMap) - 1
		}
	}
	return ret
}
