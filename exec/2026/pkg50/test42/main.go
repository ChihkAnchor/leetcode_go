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
	// 从左到右找比i高的左侧的柱子
	// 从右到左找比i高的右侧的柱子
	// 比较i左右比i高的柱子，取二者较小值，然后和i比差值，就是能接到的雨水量
	length := len(height)
	leftMax, rightMax := 0, 0
	leftHeight := make([]int, length)
	rightHeight := make([]int, length)
	for i := 0; i < length; i++ {
		leftMax = max(leftMax, height[i])
		leftHeight[i] = leftMax
	}
	for i := length - 1; i >= 0; i-- {
		rightMax = max(rightMax, height[i])
		rightHeight[i] = rightMax
	}
	ret := 0
	for i := 0; i < length; i++ {
		tmp := min(leftHeight[i], rightHeight[i])
		ret = ret + (tmp - height[i])
	}
	return ret
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
