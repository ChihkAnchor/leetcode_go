package main

import "fmt"

func main() {
	arr := []int{-1, -100, 3, 99}
	//arr := []int{1, 2, 3, 4, 5, 6, 7}
	printArrInt(arr)
	fmt.Println()
	rotate(arr, 2)
	printArrInt(arr)
}

func printArrInt(arr []int) {
	for i := 0; i < len(arr); i++ {
		fmt.Printf("%v ", arr[i])
	}
}

/*
*
给定一个整数数组 nums，将数组中的元素向右轮转 k 个位置，其中 k 是非负数。
*/
func rotate(nums []int, k int) {
	if len(nums) == 0 {
		return
	}
	k = k % len(nums)
	for i := 0; i < k; i++ {
		tmp := nums[len(nums)-1]
		for j := len(nums) - 1; j > 0; j-- {
			nums[j] = nums[j-1]
		}
		nums[0] = tmp
	}
}
