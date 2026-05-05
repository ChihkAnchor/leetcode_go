package main

import "fmt"

/**
给你一个整数数组 nums，返回 数组 answer ，其中 answer[i] 等于 nums 中除了 nums[i] 之外其余各元素的乘积 。
题目数据 保证 数组 nums之中任意元素的全部前缀元素和后缀的乘积都在  32 位 整数范围内。
请 不要使用除法，且在 O(n) 时间复杂度内完成此题。
*/

func main() {
	nums := []int{-1, 1, 0, -3, 3}
	//nums := []int{1, 2, 3, 4}
	self := productExceptSelf(nums)
	fmt.Println(self)
}

func productExceptSelf(nums []int) []int {
	l := len(nums)
	prefix, postfix := make([]int, l), make([]int, l)
	prefix[0], postfix[l-1] = 1, 1
	for i := 1; i < l; i++ {
		// prefix[i] 指的是i的前缀的乘积
		prefix[i] = prefix[i-1] * nums[i-1]
	}
	for i := l - 2; i >= 0; i-- {
		postfix[i] = postfix[i+1] * nums[i+1]
	}
	result := make([]int, l)
	for i := 0; i < l; i++ {
		result[i] = prefix[i] * postfix[i]
	}
	return result
}
