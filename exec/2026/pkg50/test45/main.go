package main

import "fmt"

/**
给定一个长度为 n 的 0 索引整数数组 nums。初始位置在下标 0。

每个元素 nums[i] 表示从索引 i 向后跳转的最大长度。换句话说，如果你在索引 i 处，你可以跳转到任意 (i + j) 处：

0 <= j <= nums[i] 且
i + j < n
返回到达 n - 1 的最小跳跃次数。测试用例保证可以到达 n - 1。

输入: nums = [2,3,1,1,4]
输出: 2
解释: 跳到最后一个位置的最小跳跃数是 2。
     从下标为 0 跳到下标为 1 的位置，跳 1 步，然后跳 3 步到达数组的最后一个位置。
*/

func main() {
	nums := []int{2, 3, 1, 1, 4}
	ret := jump(nums)
	fmt.Println(ret)
}

func jump(nums []int) int {
	// 用贪心算法，每次找到距离目标位置最远的位置，一直往前找，直到到第一个位置
	ret := 0
	// 表示当前位置
	pos := len(nums) - 1
	// 从前往后遍历，找到第一个能跳到当前位置的点位
	for true {
		for i := 0; i < pos; i++ {
			if i+nums[i] >= pos {
				// 说明能从i位置跳到pos，跳数加一
				ret++
				pos = i
				break
			}
		}
		if pos == 0 {
			break
		}
	}
	return ret
}
