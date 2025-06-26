package main

import "fmt"

/**
给你一个数组 nums 和一个值 val，你需要 原地 移除所有数值等于 val 的元素。元素的顺序可能发生改变。然后返回 nums 中与 val 不同的元素的数量。

假设 nums 中不等于 val 的元素数量为 k，要通过此题，您需要执行以下操作：

更改 nums 数组，使 nums 的前 k 个元素包含不等于 val 的元素。nums 的其余元素和 nums 的大小并不重要。
返回 k。
*/

func main() {
	nums := []int{3, 3}
	val := 3
	element := removeElement(nums, val)
	fmt.Println(nums)
	fmt.Println(element)
}

func removeElement(nums []int, val int) int {
	if len(nums) == 0 {
		return 0
	}
	// 使用双指针，一个从前往后，一个从后往前
	i, j := 0, len(nums)-1
	for i < j {
		if nums[i] == val {
			// 需要交换i j
			// 寻找可以交换的j位置
			for j > i {
				if nums[j] == val {
					j--
				} else {
					break
				}
			}
			if i < j {
				nums[i], nums[j] = nums[j], nums[i]
				i++
				j--
			} else {
				break
			}
		} else {
			i++
		}
	}
	if nums[i] != val {
		return i + 1
	} else {
		return i
	}
}
