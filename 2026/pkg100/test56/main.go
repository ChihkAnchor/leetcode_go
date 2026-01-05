package main

import (
	"fmt"
	"sort"
)

/**
以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
请你合并所有重叠的区间，并返回 一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间 。

输入：intervals = [[1,3],[2,6],[8,10],[15,18]]
输出：[[1,6],[8,10],[15,18]]
解释：区间 [1,3] 和 [2,6] 重叠, 将它们合并为 [1,6].
*/

func main() {
	intervals := [][]int{
		{1, 3},
		{2, 6},
		{8, 10},
		{15, 18},
	}
	ret := merge(intervals)
	fmt.Println(ret)
}

func merge(intervals [][]int) [][]int {
	// 按照左端点进行排序
	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] <= intervals[j][0] {
			return true
		}
		return false
	})

	ret := make([][]int, 0)
	ret = append(ret, intervals[0])
	for i := 1; i < len(intervals); i++ {
		// 判断当前区间的左端点是否在上一个的区间的右端点内
		last := ret[len(ret)-1]
		cur := intervals[i]
		if cur[0] <= last[1] {
			newRight := maxInt(last[1], cur[1])
			last[1] = newRight
		} else {
			ret = append(ret, cur)
		}
	}
	return ret
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
