package exam27

func main() {

}

/*
*
给你一个数组 nums 和一个值 val，你需要 原地 移除所有数值等于 val 的元素。元素的顺序可能发生改变。然后返回 nums 中与 val 不同的元素的数量。

假设 nums 中不等于 val 的元素数量为 k，要通过此题，您需要执行以下操作：

更改 nums 数组，使 nums 的前 k 个元素包含不等于 val 的元素。nums 的其余元素和 nums 的大小并不重要。
返回 k。
*/
func removeElement(nums []int, val int) int {
	// 从左往右遍历，找出值为val的元素
	// 从右往左遍历，找出值不为val的元素
	// 左右指针指向的元素交换，直到左右指针重复

	if len(nums) == 0 {
		return 0
	}
	left, right := 0, len(nums)-1
	for left < right {
		// 找到左边等于val的下标，如果不等于一直往前找
		for left < right && nums[left] != val {
			left++
		}
		// 找到右边不等于val的下标，如果等于一直往前找
		for left < right && nums[right] == val {
			right--
		}
		if left < right {
			// 交换元素
			nums[left], nums[right] = nums[right], nums[left]
			left++
			right--
		}
	}
	if nums[left] == val {
		return left
	} else {
		return left + 1
	}
}
