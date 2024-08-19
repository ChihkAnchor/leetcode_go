package main

import "fmt"

/**
n 个孩子站成一排。给你一个整数数组 ratings 表示每个孩子的评分。
你需要按照以下要求，给这些孩子分发糖果：
每个孩子至少分配到 1 个糖果。
相邻两个孩子评分更高的孩子会获得更多的糖果。
请你给每个孩子分发糖果，计算并返回需要准备的 最少糖果数目 。
*/

func main() {
	nums := []int{1, 0, 2}
	// nums := []int{1, 3, 4, 5, 2}
	ret := candy(nums)
	fmt.Println(ret)
}

func candy(ratings []int) int {
	// 使用双指针，默认给每个孩子分配一个
	n := len(ratings)
	if n == 1 {
		return 1
	}
	candySlice := make([]int, n)
	candySlice[0] = 1
	for i := 1; i < n; i++ {
		if ratings[i] > ratings[i-1] {
			candySlice[i] = candySlice[i-1] + 1
		} else {
			candySlice[i] = 1
		}
	}
	for i := n - 1; i > 0; i-- {
		if ratings[i-1] > ratings[i] && candySlice[i-1] <= candySlice[i] {
			candySlice[i-1] = candySlice[i] + 1
		}
	}

	ret := 0
	for i := 0; i < n; i++ {
		ret += candySlice[i]
	}
	fmt.Println(candySlice)
	return ret
}
