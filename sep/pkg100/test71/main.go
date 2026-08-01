package main

import (
	"fmt"
	"strings"
)

func main() {
	// path := "/../"
	// path := "/home/"
	// path := "/home//foo/"/
	path := "/a/./b/../../c/"
	s := simplifyPath(path)
	fmt.Println(s)
}

func simplifyPath(path string) string {

	splits := strings.Split(path, "/")
	stack := make([]string, 0)
	stack = append(stack, "/")
	for i := 0; i < len(splits); i++ {
		cur := splits[i]
		if cur == "" || cur == "." {
			continue
		}
		if cur == ".." {
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, cur)
	}
	if len(stack) != 0 {
		stack = stack[1:]
	}
	return "/" + strings.Join(stack, "/")
}
