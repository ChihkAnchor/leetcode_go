package main

import "fmt"

/**
给定一个字符串 s ，请你找出其中不含有重复字符的 最长 子串 的长度。

输入: s = "abcabcbb"
输出: 3
解释: 因为无重复字符的最长子串是 "abc"，所以其长度为 3。注意 "bca" 和 "cab" 也是正确答案。

*/

func main() {
	ret := lengthOfLongestSubstring("abba")
	fmt.Println(ret)
}

func lengthOfLongestSubstring(s string) int {
	// 使用双指针，快指针比较hashmap中是否存在重复字符
	// 慢指针更新：当快指针遇到重复字符，慢指针指向重复的下标+1
	if len(s) == 0 {
		return 0
	}
	length, left, right := len(s), 0, 0
	dupMap := make(map[byte]int)
	ret := 1
	for left <= right && right < length {
		char := s[right]
		if idx, ok := dupMap[char]; !ok {
			dupMap[char] = right
		} else if idx < left {
			dupMap[char] = right
		} else {
			left = idx + 1
			dupMap[char] = right
		}
		ret = maxInt(right-left+1, ret)
		right++
	}
	return ret
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
