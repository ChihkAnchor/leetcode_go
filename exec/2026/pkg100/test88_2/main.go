package main

import "fmt"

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
	// 从大到小进行位置排列
	total := m + n
	cur := total - 1
	i, j := m-1, n-1
	for i >= 0 && j >= 0 {
		if nums1[i] <= nums2[j] {
			nums1[cur] = nums2[j]
			j--
			cur--
		} else {
			nums1[cur] = nums1[i]
			i--
			cur--
		}
	}
	for j >= 0 {
		nums1[cur] = nums2[j]
		cur--
		j--
	}
}
