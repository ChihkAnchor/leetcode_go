package main

import "sort"

func groupAnagrams1(strs []string) [][]string {
	groups := make(map[string][]string)
	for _, word := range strs {
		b := []byte(word)
		sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
		key := string(b)
		groups[key] = append(groups[key], word)
	}

	res := make([][]string, 0, len(groups))
	for _, v := range groups {
		res = append(res, v)
	}
	return res
}
