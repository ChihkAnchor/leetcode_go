package main

import "fmt"

/**
给定整数数组 nums 和整数 k，请返回数组中第 k 个最大的元素。

请注意，你需要找的是数组排序后的第 k 个最大的元素，而不是第 k 个不同的元素。

你必须设计并实现时间复杂度为 O(n) 的算法解决此问题。

*/

func main() {
	nums := []int{3, 2, 1, 5, 6, 4}
	largest := findKthLargest(nums, 2)
	fmt.Println(largest)
}

func findKthLargest(nums []int, k int) int {
	// 边界检查
	if len(nums) == 0 || k < 1 || k > len(nums) {
		return -1 // 或者抛出错误
	}

	quickSort(nums, 0, len(nums)-1)

	// 升序排序后，第 k 大元素的索引是 len(nums) - k
	return nums[len(nums)-k]
}

func quickSort(nums []int, start, end int) {
	// 必须添加终止条件，防止死递归
	if start >= end {
		return
	}
	mid := partition(nums, start, end)
	quickSort(nums, start, mid-1)
	quickSort(nums, mid+1, end)
}

func partition(nums []int, start, end int) int {
	pivot := nums[start] // 选取第一个元素作为基准
	l, r := start, end

	for l < r {
		// 从右向左找第一个小于 pivot 的数
		// 注意：这里必须是 > pivot 才跳过，遇到 <= 停下
		for l < r && nums[r] > pivot {
			r--
		}
		// 从左向右找第一个大于 pivot 的数
		// 注意：这里必须是 <= pivot 才跳过，遇到 > 停下
		// 但因为我们选的是 nums[start] 做 pivot，且 l 初始就是 start
		// 所以第一步应该是先动 r，再动 l，或者逻辑要非常小心
		// 标准写法通常是先动右边的指针
		for l < r && nums[l] <= pivot {
			l++
		}

		if l < r {
			nums[l], nums[r] = nums[r], nums[l]
		}
	}
	// 将 pivot 归位到 l (此时 l==r)
	nums[start], nums[l] = nums[l], nums[start]
	return l
}
