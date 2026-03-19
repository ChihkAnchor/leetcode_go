package main

import "fmt"

/*
*给定一个数组 nums，编写一个函数将所有 0 移动到数组的末尾，同时保持非零元素的相对顺序。

请注意 ，必须在不复制数组的情况下原地对数组进行操作。
*/

func main() {
	nums := []int{0, 1, 0, 3, 12}
	moveZeroes(nums)
	fmt.Println(nums)
}

func moveZeroes(nums []int) {
	// 双指针，left从前向后遍历，right指向右边第一个不为0的元素，直到left>=right
	length := len(nums)
	if length <= 1 {
		return
	}
	left, right := 0, 0
	for r := length - 1; r >= 0; r-- {
		if nums[r] != 0 {
			right = r
			break
		}
	}

	for left < right {
		if nums[left] == 0 {
			// 需要把left依次向前挪一位，然后把right地方置为0
			frontNonZero(nums, left, right)
			right--
			continue
		}
		left++
	}
}

func frontNonZero(nums []int, left, right int) {
	for i := left; i < right; i++ {
		nums[i] = nums[i+1]
	}
	nums[right] = 0
}
