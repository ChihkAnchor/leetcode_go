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
	result := make([][]int, 0)
	choice := make([]int, 0)
	visit := make([]int, len(nums))
	var backtrack func()
	backtrack = func() {
		if len(choice) == len(nums) {
			// 全排列完毕，保存结果
			tmp := make([]int, len(nums))
			copy(tmp, choice)
			result = append(result, tmp)
		}
		for i := 0; i < len(nums); i++ {
			if visit[i] == 1 {
				continue
			}
			// 选择当前元素，并且标记为已访问
			choice = append(choice, nums[i])
			tmplen := len(choice)
			visit[i] = 1
			backtrack()
			// 回退重新选择
			visit[i] = 0
			choice = choice[:tmplen-1]
		}
	}
	backtrack()
	return result
}
