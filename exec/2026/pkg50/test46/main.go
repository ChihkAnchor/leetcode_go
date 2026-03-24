package main

import "fmt"

/**
给定一个不含重复数字的数组 nums ，返回其 所有可能的全排列 。你可以 按任意顺序 返回答案。

示例 1：

输入：nums = [1,2,3]
输出：[[1,2,3],[1,3,2],[2,1,3],[2,3,1],[3,1,2],[3,2,1]]
*/

func main() {
	//nums := []int{1, 2, 3}
	nums := []int{1}
	ret := permute(nums)
	fmt.Println(ret)
}

func permute(nums []int) [][]int {
	result := make([][]int, 0)
	combine := make([]int, 0)
	visit := make([]int, len(nums))
	var backtrack func()
	backtrack = func() {
		if len(combine) == len(nums) {
			// 保存结果
			tmp := make([]int, len(nums))
			copy(tmp, combine)
			result = append(result, tmp)
			return
		}
		for i := 0; i < len(nums); i++ {
			if visit[i] == 1 {
				continue
			}
			// 选择，进入递归，然后回溯
			visit[i] = 1
			target := nums[i]
			combine = append(combine, target)
			length := len(combine)
			backtrack()
			visit[i] = 0
			combine = combine[:length-1]
		}
	}
	backtrack()
	return result
}
