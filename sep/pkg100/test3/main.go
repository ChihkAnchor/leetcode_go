package main

import "fmt"

func main() {
	s := "bbbbbb"
	// s := "pwwkew"
	// s := "abcabcbb"
	res := lengthOfLongestSubstring(s)
	fmt.Println(res)
}

func lengthOfLongestSubstring(s string) int {
	left, right := 0, 0
	res := 0
	if len(s) == 0 {
		return res
	}
	dupMap := make(map[byte]int)
	for left <= right && right < len(s) {
		if lastIdx, exist := dupMap[s[right]]; exist {
			// map中存在，确定是否是在当前左右指针区间内
			if lastIdx < left {
				dupMap[s[right]] = right
			} else {
				// 更新做指针到lastIdx的右边一位
				left = lastIdx + 1
				dupMap[s[right]] = right
			}
		} else {
			dupMap[s[right]] = right
		}
		res = max(res, right-left+1)
		right += 1
	}
	return res
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
