package main

/**
整数数组 nums 按升序排列，数组中的值 互不相同 。

在传递给函数之前，nums 在预先未知的某个下标 k（0 <= k < nums.length）上进行了 向左旋转，使数组变为 [nums[k], nums[k+1], ..., nums[n-1], nums[0], nums[1], ..., nums[k-1]]（下标 从 0 开始 计数）。例如， [0,1,2,4,5,6,7] 下标 3 上向左旋转后可能变为 [4,5,6,7,0,1,2] 。

给你 旋转后 的数组 nums 和一个整数 target ，如果 nums 中存在这个目标值 target ，则返回它的下标，否则返回 -1 。

你必须设计一个时间复杂度为 O(log n) 的算法解决此问题。
*/

func search(nums []int, target int) int {
	if len(nums) == 0 {
		return -1
	}
	return binarySearch(nums, 0, len(nums)-1, target)
}

func binarySearch(nums []int, left, right, target int) int {
	if left > right {
		return -1
	}

	mid := left + (right-left)/2

	if nums[mid] == target {
		return mid
	}

	// 核心逻辑：判断哪一半是有序的
	// 注意：这里必须用 <=，因为当只有两个元素时，mid 可能等于 left
	if nums[left] <= nums[mid] {
		// 左半部分是有序的
		// 判断 target 是否在 [nums[left], nums[mid]) 这个范围内
		if nums[left] <= target && target < nums[mid] {
			return binarySearch(nums, left, mid-1, target)
		} else {
			// 否则一定在右半部分
			return binarySearch(nums, mid+1, right, target)
		}
	} else {
		// 右半部分是有序的 (nums[mid] < nums[left])
		// 判断 target 是否在 (nums[mid], nums[right]] 这个范围内
		if nums[mid] < target && target <= nums[right] {
			return binarySearch(nums, mid+1, right, target)
		} else {
			// 否则一定在左半部分
			return binarySearch(nums, left, mid-1, target)
		}
	}
}
