package main

import "fmt"

/*
*
给定 n 个非负整数表示每个宽度为 1 的柱子的高度图，计算按此排列的柱子，下雨之后能接多少雨水。
*/
func main() {
	height := []int{4, 2, 0, 3, 2, 5}
	// height := []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}
	ret := trap(height)
	fmt.Println(ret)
}

func trap(height []int) int {
	ret := 0
	for i := 0; i < len(height); i++ {
		left, right := findMaxSide(height, i)
		m := min(left, right)
		if height[i] < m {
			ret += m - height[i]
		}
	}
	return ret
}

func findMaxSide(height []int, mid int) (maxLeft, maxRight int) {
	i, j := 0, len(height)-1
	for ; i < mid; i++ {
		maxLeft = max(maxLeft, height[i])
	}
	for ; j > mid; j-- {
		maxRight = max(maxRight, height[j])
	}
	return
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}
