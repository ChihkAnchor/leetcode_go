package main

import "fmt"

/**
给定一个未排序的整数数组 nums ，找出数字连续的最长序列（不要求序列元素在原数组中连续）的长度。
请你设计并实现时间复杂度为 O(n) 的算法解决此问题。

输入：nums = [100,4,200,1,3,2]
输出：4
解释：最长数字连续序列是 [1, 2, 3, 4]。它的长度为 4。


输入：nums = [0,3,7,2,5,8,4,6,0,1]
输出：9
*/

func main() {
	// nums := []int{100, 4, 200, 1, 3, 2}
	nums := []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}
	ret := longestConsecutive(nums)
	fmt.Println(ret)
}

func longestConsecutive(nums []int) int {
	vmap := make(map[int]bool, 0)
	for _, value := range nums {
		vmap[value] = true
	}
	ret := 0
	for key, _ := range vmap {
		// 判断比key小一个的值是否在map中
		tmp := 1
		if _, ok := vmap[key-1]; !ok {
			// 以key为起点开始计数
			cur := key + 1
			for {
				if _, exist := vmap[cur]; exist {
					tmp++
					cur++
				} else {
					break
				}
			}
		}
		ret = maxInt(ret, tmp)
	}
	return ret
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
