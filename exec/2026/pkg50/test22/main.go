package main

import "fmt"

/**
数字 n 代表生成括号的对数，请你设计一个函数，用于能够生成所有可能的并且 有效的 括号组合。

示例 1：
输入：n = 3
输出：["((()))","(()())","(())()","()(())","()()()"]
*/

func main() {
	res := generateParenthesis(3)
	fmt.Println(res)
}

func generateParenthesis(n int) []string {
	result := make([]string, 0)
	var backtrack func(cur string, leftNum, rightNum int)
	backtrack = func(cur string, leftNum, rightNum int) {
		if len(cur) == 2*n {
			result = append(result, cur)
			return
		}
		if leftNum < n {
			backtrack(cur+"(", leftNum+1, rightNum)
		}
		if rightNum < leftNum {
			backtrack(cur+")", leftNum, rightNum+1)
		}
	}
	backtrack("", 0, 0)
	return result
}
