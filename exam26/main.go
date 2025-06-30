package main

import "fmt"

func main() {
	arr := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	noDup := removeDuplicates(arr)
	for i := 0; i < noDup; i++ {
		fmt.Println(arr[i])
	}
}

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	existMap := make(map[int]bool, len(nums))
	noDup := 0
	for i := 0; i < len(nums); i++ {
		element := nums[i]
		if _, ok := existMap[element]; !ok {
			// 第一次出现该数字
			existMap[element] = true
			nums[noDup] = element
			noDup++
		}
	}
	return noDup
}
