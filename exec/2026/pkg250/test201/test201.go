package main

import "fmt"

/**
给你两个整数 left 和 right ，表示区间 [left, right] ，返回此区间内所有数字 按位与 的结果（包含 left 、right 端点）。

*/

func main() {
	left := 5
	right := 7
	res := rangeBitwiseAnd(left, right)
	fmt.Println(res)
}

func rangeBitwiseAnd(left int, right int) int {
	cnt := 0
	result := 0
	for left != right {
		left = left >> 1
		right = right >> 1
		cnt++
	}
	result = left << cnt
	return result
}
