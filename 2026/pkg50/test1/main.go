package main

import "fmt"

/**
给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出 和为目标值 target  的那 两个 整数，并返回它们的数组下标。

你可以假设每种输入只会对应一个答案，并且你不能使用两次相同的元素。

你可以按任意顺序返回答案。
*/

func main() {
	nums := []int{3, 2, 4}
	ret := twoSum(nums, 6)
	fmt.Println(ret)
}

func twoSum(nums []int, target int) []int {
	ret := make([]int, 0)
	m := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		tmp := target - nums[i]
		if idx, exist := m[tmp]; exist {
			ret = append(ret, idx, i)
			break
		}
		m[nums[i]] = i
	}
	return ret
}
