package main

import "fmt"

/**
给你两个字符串：ransomNote 和 magazine ，判断 ransomNote 能不能由 magazine 里面的字符构成。

如果可以，返回 true ；否则返回 false 。

magazine 中的每个字符只能在 ransomNote 中使用一次。
*/

func main() {
	ransomNote := "aa"
	magazine := "aab"
	construct := canConstruct(ransomNote, magazine)
	fmt.Println(construct)
}

func canConstruct(ransomNote string, magazine string) bool {
	charmap := make(map[byte]int, 0)
	for i := 0; i < len(magazine); i++ {
		if cnt, exist := charmap[magazine[i]]; exist {
			charmap[magazine[i]] = cnt + 1
		} else {
			charmap[magazine[i]] = 1
		}
	}
	for i := 0; i < len(ransomNote); i++ {
		curchar := ransomNote[i]
		if cnt, exist := charmap[curchar]; !exist {
			return false
		} else if cnt <= 0 {
			return false
		} else {
			charmap[curchar] = cnt - 1
		}
	}
	return true
}
