package main

import "fmt"

/**
给你一个数组 nums 和一个值 val，你需要 原地 移除所有数值等于 val 的元素。元素的顺序可能发生改变。然后返回 nums 中与 val 不同的元素的数量。

假设 nums 中不等于 val 的元素数量为 k，要通过此题，您需要执行以下操作：

更改 nums 数组，使 nums 的前 k 个元素包含不等于 val 的元素。nums 的其余元素和 nums 的大小并不重要。
返回 k。
*/

func main() {
	//nums := []int{3, 2, 2, 3}
	nums := []int{0, 1, 2, 2, 3, 0, 4, 2}
	val := 2
	element := removeElement(nums, val)
	fmt.Println(nums, element)
}

func removeElement(nums []int, val int) int {
	if len(nums) == 0 {
		return 0
	}
	// 使用双指针，i j 分别从前后两端遍历，直到二者相遇
	// i负责放置于val不相等的元素，j负责放置与val值相等的元素
	i, j := 0, len(nums)-1
	for i < j {
		if nums[i] != val {
			i++
		} else {
			nums[i], nums[j] = nums[j], nums[i]
			j--
		}
	}
	if nums[i] == val {
		return i
	}
	return i + 1
}
