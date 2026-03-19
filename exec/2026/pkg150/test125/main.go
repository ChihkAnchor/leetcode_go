package main

import (
	"fmt"
	"strings"
)

/**
如果在将所有大写字符转换为小写字符、并移除所有非字母数字字符之后，短语正着读和反着读都一样。则可以认为该短语是一个 回文串 。

字母和数字都属于字母数字字符。

给你一个字符串 s，如果它是 回文串 ，返回 true ；否则，返回 false 。



示例 1：

输入: s = "A man, a plan, a canal: Panama"
输出：true
解释："amanaplanacanalpanama" 是回文串。
*/

func main() {
	// fmt.Println('a', 'z', '0', '9')
	palindrome := isPalindrome(" ")
	// palindrome := isPalindrome("0P")
	// palindrome := isPalindrome("A man, a plan, a canal: Panama")
	fmt.Println(palindrome)
}

func isPalindrome(s string) bool {
	lower := strings.ToLower(s)
	newStr := ""
	for i := 0; i < len(s); i++ {
		// 判断是否是小写英文字符
		if (lower[i] > 96 && lower[i] < 123) || (lower[i] > 47 && lower[i] < 58) {
			newStr += string(lower[i])
		}
	}
	i := 0
	j := len(newStr) - 1
	for i < j {
		if newStr[i] != newStr[j] {
			return false
		}
		i++
		j--
	}
	return true
}
