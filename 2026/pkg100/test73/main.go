package main

import "fmt"

/*
*
给定一个 m x n 的矩阵，如果一个元素为 0 ，则将其所在行和列的所有元素都设为 0 。请使用 原地 算法。
*/
func main() {
	// [1,1,1],[1,0,1],[1,1,1]
	matrix := [][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}
	setZeroes(matrix)
	fmt.Println(matrix)
}

type point struct {
	x int
	y int
}

func setZeroes(matrix [][]int) {
	// 先找到元素为0的下标
	m, n := len(matrix), len(matrix[0])
	zeroPoints := make([]point, 0)
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if matrix[i][j] == 0 {
				zeroPoints = append(zeroPoints, point{i, j})
			}
		}
	}

	rowMap, columnMap := make(map[int]int), make(map[int]int)
	for _, zeroPoint := range zeroPoints {
		row := zeroPoint.x
		col := zeroPoint.y
		if _, exist := rowMap[row]; !exist {
			// 这一行没有置为0，执行置为0
			rowMap[row] = 1
			for i := 0; i < n; i++ {
				matrix[row][i] = 0
			}
		}
		if _, exist := columnMap[col]; !exist {
			columnMap[col] = 1
			for i := 0; i < m; i++ {
				matrix[i][col] = 0
			}
		}
	}

}
