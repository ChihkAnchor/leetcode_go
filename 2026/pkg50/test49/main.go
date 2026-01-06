package main

import (
	"fmt"
	"sort"
)

/*
给你一个字符串数组，请你将 字母异位词 组合在一起。可以按任意顺序返回结果列表。

示例 1:
输入: strs = ["eat", "tea", "tan", "ate", "nat", "bat"]
输出: [["bat"],["nat","tan"],["ate","eat","tea"]]
*/

func main() {
	strs := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	ret := groupAnagrams(strs)
	fmt.Println(ret)
}

func groupAnagrams(strs []string) [][]string {
	posmap := make(map[string][]int)
	dest := make([]string, len(strs))
	for i := 0; i < len(strs); i++ {
		dest[i] = strs[i]
	}
	for i, _ := range strs {
		strbyte := []byte(strs[i])
		sort.Slice(strbyte, func(i, j int) bool { return strbyte[i] < strbyte[j] })
		strs[i] = string(strbyte)
	}
	fmt.Println(strs)
	for i, str := range strs {
		if pos, ok := posmap[str]; ok {
			pos = append(pos, i)
			posmap[str] = pos
		} else {
			tmp := make([]int, 0)
			tmp = append(tmp, i)
			posmap[str] = tmp
		}
	}
	fmt.Println(posmap)
	ret := make([][]string, 0)
	for _, pos := range posmap {
		tmp := make([]string, 0)
		for _, p := range pos {
			tmp = append(tmp, dest[p])
		}
		ret = append(ret, tmp)
	}
	return ret
}
