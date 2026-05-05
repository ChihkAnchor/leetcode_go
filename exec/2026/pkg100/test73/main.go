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
	hmap, vmap := make(map[int]int), make(map[int]int)
	//遍历取值为0的元素
	rows, cols := len(matrix), len(matrix[0])
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if matrix[i][j] == 0 {
				hmap[i] = i
				vmap[j] = j
			}
		}
	}

	// 把行和列都置为0
	for key, _ := range hmap {
		for j := 0; j < cols; j++ {
			matrix[key][j] = 0
		}
	}

	for key, _ := range vmap {
		for i := 0; i < rows; i++ {
			matrix[i][key] = 0
		}
	}
}
