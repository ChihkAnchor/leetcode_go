package main

func main() {

}

/*
*
给定一个大小为 n 的数组 nums ，返回其中的多数元素。多数元素是指在数组中出现次数 大于 ⌊ n/2 ⌋ 的元素。

你可以假设数组是非空的，并且给定的数组总是存在多数元素。
*/
func majorityElement(nums []int) int {
	mp := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		ele := nums[i]
		if cnt, ok := mp[ele]; !ok {
			mp[ele] = 1
		} else {
			mp[ele] = cnt + 1
		}
	}
	ret := 0
	retEle := nums[0]
	for k, v := range mp {
		if v > ret {
			ret = v
			retEle = k
		}
	}
	return retEle
}
