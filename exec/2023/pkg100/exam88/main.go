package main

import "fmt"

/**
给你两个按 非递减顺序 排列的整数数组 nums1 和 nums2，另有两个整数 m 和 n ，分别表示 nums1 和 nums2 中的元素数目。
请你 合并 nums2 到 nums1 中，使合并后的数组同样按 非递减顺序 排列。
注意：最终，合并后数组不应由函数返回，而是存储在数组 nums1 中。为了应对这种情况，nums1 的初始长度为 m + n，其中前 m 个元素表示应合并的元素，后 n 个元素为 0 ，应忽略。nums2 的长度为 n 。
*/

func main() {
	num1 := []int{1, 2, 3, 0, 0}
	num2 := []int{1, 2}
	merge(num1, 3, num2, 2)
	fmt.Println(num1)
}

// 不申请额外内存
func merge(nums1 []int, m int, nums2 []int, n int) {
	cur, j := 0, 0
	for j < n && cur < m+j {
		if nums1[cur] <= nums2[j] {
			cur++
		} else {
			// 后移一位，并赋值
			lastIndex := m + j
			for lastIndex > cur {
				nums1[lastIndex] = nums1[lastIndex-1]
				lastIndex--
			}
			nums1[cur] = nums2[j]
			cur++
			j++
		}
	}
	for j < n && cur < m+n {
		nums1[cur] = nums2[j]
		cur++
		j++
	}
}
