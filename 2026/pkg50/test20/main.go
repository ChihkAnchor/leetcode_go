package main

import (
	"errors"
	"fmt"
)

/**
给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串 s ，判断字符串是否有效。
有效字符串需满足：
左括号必须用相同类型的右括号闭合。
左括号必须以正确的顺序闭合。
每个右括号都有一个对应的相同类型的左括号。
*/

func main() {
	s := "(["
	// s := "()[]{}"
	valid := isValid(s)
	fmt.Println(valid)
}

func isValid(s string) bool {
	stackvar := &stack{}
	for i := 0; i < len(s); i++ {
		cur := s[i]
		if cur == '(' || cur == '{' || cur == '[' {
			stackvar.push(cur)
		} else {
			front, err := stackvar.pop()
			if err != nil {
				return false
			}
			switch front {
			case '(':
				if cur == ')' {
					continue
				} else {
					return false
				}
			case '{':
				if cur == '}' {
					continue
				} else {
					return false
				}
			case '[':
				if cur == ']' {
					continue
				} else {
					return false
				}
			}
		}

	}
	if stackvar.len() != 0 {
		return false
	}
	return true
}

// 自己实现一个栈
type stack struct {
	str    []uint8
	length int
}

func (s *stack) push(str uint8) {
	s.str = append(s.str, str)
	s.length++
}

func (s *stack) pop() (uint8, error) {
	if len(s.str) == 0 {
		return 0, errors.New("stack is empty")
	}
	ret := s.str[s.length-1]
	s.length--
	s.str = s.str[:s.length]
	return ret, nil
}

func (s *stack) len() int {
	return s.length
}
