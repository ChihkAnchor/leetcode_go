package main

import "fmt"

func main() {
	s := "()[]{})"
	valid := isValid(s)
	fmt.Println(valid)
}

func isValid(s string) bool {
	if len(s) == 1 {
		return false
	}
	length := len(s)
	stack := make([]byte, 0)
	for i := 0; i < length; i++ {
		if s[i] == '(' || s[i] == '{' || s[i] == '[' {
			stack = append(stack, s[i])
			continue
		}
		if s[i] == ')' || s[i] == '}' || s[i] == ']' {
			if len(stack) == 0 {
				return false
			}
			tmp := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			switch tmp {
			case '(':
				if s[i] != ')' {
					return false
				}
			case '{':
				if s[i] != '}' {
					return false
				}
			case '[':
				if s[i] != ']' {
					return false
				}
			}
		}
	}
	if len(stack) != 0 {
		return false
	}
	return true
}
