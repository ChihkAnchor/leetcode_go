package main

import "fmt"

/**
给你一个 非严格递增排列 的数组 nums ，请你 原地 删除重复出现的元素，使每个元素 只出现一次 ，返回删除后数组的新长度。元素的 相对顺序 应该保持 一致 。然后返回 nums 中唯一元素的个数。

考虑 nums 的唯一元素的数量为 k。去重后，返回唯一元素的数量 k。

nums 的前 k 个元素应包含 排序后 的唯一数字。下标 k - 1 之后的剩余元素可以忽略。
*/

func main() {
	//nums := []int{1, 1, 2}
	nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	ret := removeDuplicates(nums)
	fmt.Println(ret, nums)
}

func removeDuplicates(nums []int) int {
	dupMap := make(map[int]int, 0)
	// 使用双指针，i j 分别指向头和尾，头尾分别表示不重复的元素和重复的元素
	i, j := 0, len(nums)-1
	for i < j {
		cur := nums[i]
		if _, exist := dupMap[cur]; !exist {
			dupMap[cur] = 1
			i++
		} else {
			// i遇到了重复的元素，所有元素往前移动， 把i处的元素移动到j，完成交换，j--
			for m := i; m < j; m++ {
				nums[m] = nums[m+1]
			}
			nums[j] = cur
			j--
		}
	}
	if _, ok := dupMap[nums[i]]; !ok {
		return i + 1
	}
	return i
}
