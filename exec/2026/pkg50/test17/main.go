package main

import "fmt"

/**
给定一个仅包含数字 2-9 的字符串，返回所有它能表示的字母组合。答案可以按 任意顺序 返回。
*/

func main() {
	combinations := letterCombinations("23")
	fmt.Println(combinations)
}

func letterCombinations(digits string) []string {
	ret := make([]string, 0)
	letterChoice(digits, "", &ret)
	return ret
}

var num2letter = map[string]string{
	"2": "abc",
	"3": "def",
	"4": "ghi",
	"5": "jkl",
	"6": "mno",
	"7": "pqrs",
	"8": "tuv",
	"9": "wxyz",
}

func letterChoice(digits string, preResult string, ret *[]string) {
	if len(digits) == 1 {
		letters := num2letter[digits]
		for _, char := range letters {
			tmp := preResult + string(char)
			*ret = append(*ret, tmp)
		}
		return
	}
	cur := digits[0]
	digits = digits[1:]
	letters := num2letter[string(cur)]
	for _, char := range letters {
		letterChoice(digits, preResult+string(char), ret)
	}
}
