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
	quickSort(nums, 0, len(nums)-1)
	return nums[k-1]
}

func quickSort(arr []int, left, right int) {
	if left >= right {
		return
	}
	mid := partition(arr, 0, right)
	quickSort(arr, left, mid-1)
	quickSort(arr, mid+1, right)
}

func partition(arr []int, left, right int) int {
	// 选一个点作为交换点
	pivot := arr[right]
	// lessPivot 记录小于 pivot的最后一个下标
	lessPivot := left - 1
	for i := left; i < right; i++ {
		if arr[i] >= pivot {
			lessPivot++
			arr[lessPivot], arr[i] = arr[i], arr[lessPivot]
		}
	}
	arr[lessPivot+1], arr[right] = arr[right], arr[lessPivot+1]
	return lessPivot + 1
}
