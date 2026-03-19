package main

import "fmt"

/**
给定一个 m x n 的矩阵，如果一个元素为 0 ，则将其所在行和列的所有元素都设为 0 。请使用 原地 算法。

输入：matrix = [[0,1,2,0],[3,4,5,2],[1,3,1,5]]
输出：[[0,0,0,0],[0,4,5,0],[0,3,1,0]]

*/

func main() {
	matrix := [][]int{
		[]int{0, 1, 2, 0},
		[]int{3, 4, 5, 2},
		[]int{1, 3, 1, 5},
	}
	setZeroes(matrix)
	fmt.Println(matrix)
}

func setZeroes(matrix [][]int) {
	// 记录那些行和列需要置零，为了避免重复置零影响时间复杂度，使用map去重
	hmap, vmap := make(map[int]bool), make(map[int]bool)
	m := len(matrix)
	n := len(matrix[0])

	// 找到值为0的元素的位置
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if matrix[i][j] == 0 {
				hmap[i] = true
				vmap[j] = true
			}
		}
	}

	for idx, _ := range hmap {
		for i := 0; i < n; i++ {
			matrix[idx][i] = 0
		}
	}
	for idx, _ := range vmap {
		for i := 0; i < m; i++ {
			matrix[i][idx] = 0
		}
	}
}
