package main

import "fmt"

/**
n 个孩子站成一排。给你一个整数数组 ratings 表示每个孩子的评分。

你需要按照以下要求，给这些孩子分发糖果：

每个孩子至少分配到 1 个糖果。
相邻两个孩子中，评分更高的那个会获得更多的糖果。
请你给每个孩子分发糖果，计算并返回需要准备的 最少糖果数目 。

输入：ratings = [1,0,2]
输出：5
解释：你可以分别给第一个、第二个、第三个孩子分发 2、1、2 颗糖果。

*/

func main() {
	ratings := []int{1, 0, 2}
	// ratings := []int{1, 3, 4, 5, 2}
	ret := candy(ratings)
	fmt.Println(ret)
}

func candy(ratings []int) int {
	if len(ratings) == 0 {
		return 0
	}
	if len(ratings) == 1 {
		return 1

	}
	// 从左向右遍历，保证在右边的孩子评分比左边孩子高的情况下，糖果一定比左边孩子多
	nums := make([]int, len(ratings))
	nums[0] = 1
	for i := 1; i < len(ratings); i++ {
		if ratings[i] > ratings[i-1] {
			nums[i] = nums[i-1] + 1
		} else {
			nums[i] = 1
		}
	}
	// 从右向左遍历，保证在左边的孩子评分比右边孩子高的情况下，糖果一定比右边孩子多
	ret := nums[len(ratings)-1]
	for i := len(ratings) - 2; i >= 0; i-- {
		if ratings[i] > ratings[i+1] && nums[i] <= nums[i+1] {
			nums[i] = nums[i+1] + 1
		}
		ret += nums[i]
	}
	fmt.Println(nums)
	return ret
}
