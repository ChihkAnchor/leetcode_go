package main

import "fmt"

func main() {
	s := "babad"
	palindrome := longestPalindrome(s)
	fmt.Println(palindrome)
}

func longestPalindrome(s string) string {
	if len(s) == 0 {
		return ""
	}
	maxLen, startPos, endPos := 0, 0, 0
	// 选中心点，以中心点向两侧展开，确认是否为回文串
	for center := 0; center < len(s); center++ {
		start, end := palindromePosition(s, center, center)
		cnt := end - start + 1
		if center+1 < len(s) && s[center] == s[center+1] {
			start2, end2 := palindromePosition(s, center, center+1)
			if cnt < end2-start2+1 {
				cnt = end2 - start2 + 1
				start, end = start2, end2
			}
		}
		if cnt > maxLen {
			maxLen = cnt
			startPos, endPos = start, end
		}
	}
	return s[startPos : endPos+1]
}

func palindromePosition(s string, c1, c2 int) (start, end int) {
	for c1 >= 0 && c2 < len(s) {
		if s[c1] == s[c2] {
			c1--
			c2++
		} else {
			break
		}
	}
	return c1 + 1, c2 - 1
}
