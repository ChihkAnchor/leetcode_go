package main

import "fmt"

func main() {

	//arr := []int{1, 1, 1, 2, 2, 3}
	arr := []int{0, 0, 1, 1, 1, 1, 2, 3, 3}
	noDup := removeDuplicates(arr)
	for i := 0; i < noDup; i++ {
		fmt.Println(arr[i])
	}
}

/*
*
给你一个有序数组 nums ，请你 原地 删除重复出现的元素，使得出现次数超过两次的元素只出现两次 ，返回删除后数组的新长度。

不要使用额外的数组空间，你必须在 原地 修改输入数组 并在使用 O(1) 额外空间的条件下完成。
*/
func removeDuplicates(nums []int) int {
	if len(nums) <= 2 {
		return len(nums)
	}
	//用快慢指针，快指针用于遍历数组中的元素，慢指针用于判断是否能把快指针的值放到当前位置上
	i, j := 1, 2
	for ; j < len(nums); j++ {
		// 判断j的值是否与i相同
		// 赋值之前更新慢指针的索引
		fast := nums[j]
		if nums[i] == fast {
			// 快慢指针的值相同
			if nums[i] == nums[i-1] {
				// 慢指针已经有两个元素了，快指针往后遍历
				continue
			} else {
				// 慢指针没有两个元素，将快指针的值赋值给慢指针
				i++
				nums[i] = fast
			}
		} else {
			// 快慢指针的值不相同
			i++
			nums[i] = fast
		}
	}
	return i + 1
}
