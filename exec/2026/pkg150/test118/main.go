package main

import "fmt"

/**
给定一个非负整数 numRows，生成「杨辉三角」的前 numRows 行。

在「杨辉三角」中，每个数是它左上方和右上方的数的和。
*/

func main() {
	ret := generate(5)
	fmt.Println(ret)
}

func generate(numRows int) [][]int {
	// 生成方法（递推公式）
	// 第 n 行第 k 个数字可以用公式计算：
	// C(n, k) = C(n-1, k-1) + C(n-1, k)
	// 其中 C(n, k) 是组合数，即从 n 个元素中选 k 个的组合数。
	ret := make([][]int, 0)
	if numRows == 0 {
		return ret
	}
	ret = append(ret, []int{1})
	if numRows == 1 {
		return ret
	}
	for row := 1; row < numRows; row++ {
		length := row + 1
		tmp := make([]int, 0)
		lastRow := ret[len(ret)-1]
		for i := 0; i < length; i++ {
			if i == 0 {
				tmp = append(tmp, 1)
				continue
			}
			if i == length-1 {
				tmp = append(tmp, 1)
				continue
			}
			curEle := lastRow[i-1] + lastRow[i]
			tmp = append(tmp, curEle)
		}
		ret = append(ret, tmp)
	}
	return ret
}
