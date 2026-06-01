package main

/**
1 两数之和

给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出 和为目标值 的那 两个 整数，并返回它们的数组下标。

你可以假设每种输入只会对应一个答案，并且你不能使用同一个元素两次。你可以按任意顺序返回答案。
*/

func main() {

}

func addtwo(nums []int, target int) []int {
	if len(nums) <= 1 {
		return nil
	}
	ans := make([]int, 2)
	for i := 0; i < len(nums)-1; i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				ans[0] = i
				ans[1] = j
				return ans
			}
		}
	}
	return ans
}
