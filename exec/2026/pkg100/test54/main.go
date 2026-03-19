package main

import "fmt"

/**
给你一个 m 行 n 列的矩阵 matrix ，请按照 顺时针螺旋顺序 ，返回矩阵中的所有元素。
*/

func main() {
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	result := spiralOrder(matrix)
	fmt.Println(result) // Output: [1 2 3 6 9 8 7 4 5]
}

func spiralOrder(matrix [][]int) []int {
	ret := make([]int, 0)
	if len(matrix) == 0 {
		return ret
	}
	m, n := len(matrix), len(matrix[0])
	left, right, top, bottom := 0, n-1, 0, m-1

	for left <= right && top <= bottom {
		// 从左向右遍历
		for i := left; i <= right; i++ {
			ret = append(ret, matrix[top][i])
		}
		// 从上到下遍历
		for j := top + 1; j <= bottom; j++ {
			ret = append(ret, matrix[j][right])
		}
		// 如果只有一行或者一列的情况需要判断
		if left < right && top < bottom {
			// 从右向左遍历
			for i := right - 1; i >= left; i-- {
				ret = append(ret, matrix[bottom][i])
			}
			// 从下向上遍历
			for j := bottom - 1; j >= top+1; j-- {
				ret = append(ret, matrix[j][left])
			}
		}
		left++
		right--
		top++
		bottom--
	}
	return ret
}
