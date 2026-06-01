package main

import "sort"

/**
49 字母异位词分组、128 最长连续序列、238 除自身以外数组的乘积、560 和为 K 的子数组
*/

func main() {

}

func groupAnagrams(words []string) [][]string {
	dupMap := make(map[string][]string)
	ans := make([][]string, 0)
	for _, word := range words {
		sorted := sortWord(word)
		if _, ok := dupMap[sorted]; ok {
			dupMap[sorted] = append(dupMap[sorted], word)
		} else {
			dupMap[sorted] = []string{word}
		}
	}
	for _, v := range dupMap {
		ans = append(ans, v)
	}
	return ans
}

func sortWord(word string) string {
	b := []byte(word)
	sort.Slice(b, func(i, j int) bool {
		return word[i] < word[j]
	})
	return word
}
