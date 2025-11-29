package main

import "fmt"

/**
给定一个字符串 s ，请你找出其中不含有重复字符的 最长 子串 的长度。

输入: s = "abcabcbb"
输出: 3
解释: 因为无重复字符的最长子串是 "abc"，所以其长度为 3。注意 "bca" 和 "cab" 也是正确答案。

*/

func main() {
	ret := lengthOfLongestSubstring("bbbbb")
	fmt.Println(ret)
}

func lengthOfLongestSubstring(s string) int {
	// 使用双指针，快指针比较hashmap中是否存在重复字符
	// 慢指针更新：当快指针遇到重复字符，慢指针指向重复的下标+1
	if len(s) == 0 {
		return 0
	}
	ret := 1
	slow, fast := 0, 0
	dupMap := make(map[byte]int, 0)
	length := len(s)
	for slow <= fast && fast < length {
		cur := s[fast]
		// fast指针向后遍历，如果hashmap中存在重复元素，调整slow指针
		if idx, exist := dupMap[cur]; exist {
			for m := slow; m <= idx; m++ {
				delete(dupMap, s[m])
			}
			slow = idx + 1
		} else {
			// hashmap中不存在重复元素，重新计算长度，然后fast向后移动
			tmp := fast - slow + 1
			if tmp > ret {
				ret = tmp
			}
			dupMap[cur] = fast
			fast++
		}
	}
	return ret
}
