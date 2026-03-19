package main

import (
	"fmt"
)

/**
给你两个按 非递减顺序 排列的整数数组 nums1 和 nums2，另有两个整数 m 和 n ，分别表示 nums1 和 nums2 中的元素数目。

请你 合并 nums2 到 nums1 中，使合并后的数组同样按 非递减顺序 排列。

注意：最终，合并后数组不应由函数返回，而是存储在数组 nums1 中。为了应对这种情况，nums1 的初始长度为 m + n，其中前 m 个元素表示应合并的元素，后 n 个元素为 0 ，应忽略。nums2 的长度为 n 。
*/

func main() {
	nums1 := []int{1, 2, 3, 0, 0, 0}
	nums2 := []int{2, 5, 6}
	merge(nums1, 3, nums2, 3)
	fmt.Println(nums1)
}

func merge(nums1 []int, m int, nums2 []int, n int) {
	// 使用双指针，i j分别指向两个数组
	// 比较两个数组，如果nums1小于nums2， nums1指针后移
	// 如果nums1大于nums2，nums1中所有可用元素后移一位
	// 如果判断可用元素，可用元素的下标 m+j-1 -> m+j
	i, j := 0, 0
	// 循环遍历条件，nums1先遍历完，nums2剩余数据需要放在nums1里面
	// 如果nums2先遍历完，说明nums1最后一个元素就是原本在nums1中
	for j < n && i <= j+m-1 {
		if nums1[i] <= nums2[j] {
			i++
		} else {
			moveBack(nums1, i+1, m+j)
			nums1[i] = nums2[j]
			j++
			i++
		}
	}
	for j < n {
		nums1[i] = nums2[j]
		i++
		j++
	}
}

func moveBack(nums []int, start, end int) {
	for r := end; r >= start; r-- {
		nums[r] = nums[r-1]
	}
}
