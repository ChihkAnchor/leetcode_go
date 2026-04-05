package main

import "fmt"

/**
给定 n 个非负整数表示每个宽度为 1 的柱子的高度图，计算按此排列的柱子，下雨之后能接多少雨水。
*/

func main() {
	height := []int{4, 2, 0, 3, 2, 5}
	// height := []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}
	ret := trap(height)
	fmt.Println(ret)
}

func trap(height []int) int {
	result := 0
	// 从左向右、从右向左分别遍历
	length := len(height)
	maxleft, maxright := height[0], height[length-1]
	l, r := 0, length-1
	for l < r {
		// 更新左右两边的当前最大值
		maxleft = max(height[l], maxleft)
		maxright = max(height[r], maxright)
		// 核心逻辑：哪边矮，就先算哪边的水
		if maxleft < maxright {
			// 如果左边矮，说明左边是短板，水位由 leftMax 决定
			result += maxleft - height[l]
			l++
		} else {
			// 如果右边矮（或相等），说明右边是短板，水位由 rightMax 决定
			result += maxright - height[r]
			r--
		}
	}
	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
