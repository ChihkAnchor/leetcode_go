package main

import (
	"fmt"
	"strconv"
)

/**
给你一个字符串数组 tokens ，表示一个根据 逆波兰表示法 表示的算术表达式。

请你计算该表达式。返回一个表示表达式值的整数。

注意：
	有效的算符为 '+'、'-'、'*' 和 '/' 。
	每个操作数（运算对象）都可以是一个整数或者另一个表达式。
	两个整数之间的除法总是 向零截断 。
	表达式中不含除零运算。
	输入是一个根据逆波兰表示法表示的算术表达式。
	答案及所有中间计算结果可以用 32 位 整数表示。
*/

func main() {
	tokens := []string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"}
	//tokens := []string{"4", "13", "5", "/", "+"}
	//tokens := []string{"2", "1", "+", "3", "*"}
	rpn := evalRPN(tokens)
	fmt.Println(rpn)
}

func evalRPN(tokens []string) int {
	stack := make([]int, 0)
	for _, token := range tokens {
		switch token {
		case "+", "-", "*", "/":
			right := stack[len(stack)-1]
			stack = stack[0 : len(stack)-1]
			left := stack[len(stack)-1]
			stack = stack[0 : len(stack)-1]
			if token == "+" {
				stack = append(stack, left+right)
			} else if token == "-" {
				stack = append(stack, left-right)
			} else if token == "*" {
				stack = append(stack, left*right)
			} else {
				stack = append(stack, left/right)
			}
		default:
			num, _ := strconv.Atoi(token)
			stack = append(stack, num)
		}
	}
	return stack[0]
}
