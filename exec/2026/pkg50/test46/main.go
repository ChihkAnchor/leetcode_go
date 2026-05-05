package main

import "fmt"

/**
给定一个不含重复数字的数组 nums ，返回其 所有可能的全排列 。你可以 按任意顺序 返回答案。

示例 1：

输入：nums = [1,2,3]
输出：[[1,2,3],[1,3,2],[2,1,3],[2,3,1],[3,1,2],[3,2,1]]
*/

func main() {
	nums := []int{1, 2, 3}
	//nums := []int{1}
	ret := permute(nums)
	fmt.Println(ret)
}

func permute(nums []int) [][]int {
	length := len(nums)
	result := make([][]int, 0)
	visit := make([]int, length)
	oncePermute := make([]int, 0)

	backtrace := func() {}
	backtrace = func() {
		if len(oncePermute) == length {
			tmp := make([]int, length)
			copy(tmp, oncePermute)
			result = append(result, tmp)
			return
		}
		for i := 0; i < length; i++ {
			if visit[i] == 1 {
				continue
			}
			// 选择第i个元素
			visit[i] = 1
			oncePermute = append(oncePermute, nums[i])
			tmplen := len(oncePermute)
			backtrace()
			oncePermute = oncePermute[:tmplen-1]
			visit[i] = 0
		}
	}
	backtrace()
	return result
}
