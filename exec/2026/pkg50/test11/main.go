package main

import "fmt"

/**
给定一个长度为 n 的整数数组 height 。有 n 条垂线，第 i 条线的两个端点是 (i, 0) 和 (i, height[i]) 。

找出其中的两条线，使得它们与 x 轴共同构成的容器可以容纳最多的水。

返回容器可以储存的最大水量。

说明：你不能倾斜容器。
*/

func main() {
	height := []int{1, 1}
	// height := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
	area := maxArea(height)
	fmt.Println(area)
}

func maxArea(height []int) int {
	l, r := 0, len(height)-1
	ret := 0
	for l < r {
		if height[l] < height[r] {
			tmp := height[l] * (r - l)
			if tmp > ret {
				ret = tmp
			}
			l++
		} else {
			tmp := height[r] * (r - l)
			if tmp > ret {
				ret = tmp
			}
			r--
		}
	}
	return ret
}
