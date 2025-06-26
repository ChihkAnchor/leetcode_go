package main

import (
	"fmt"
	"strconv"
)

/**
给定一个  无重复元素 的 有序 整数数组 nums 。
返回 恰好覆盖数组中所有数字 的 最小有序 区间范围列表 。也就是说，nums 的每个元素都恰好被某个区间范围所覆盖，并且不存在属于某个范围但不属于 nums 的数字 x 。
列表中的每个区间范围 [a,b] 应该按如下格式输出：
"a->b" ，如果 a != b
"a" ，如果 a == b
*/

func main() {
	nums := []int{0, 2, 3, 4, 6, 8, 9}
	// nums := []int{0, 1, 2, 4, 5, 7}
	ranges := summaryRanges(nums)
	fmt.Println(ranges)
}

func summaryRanges(nums []int) []string {
	rangeStr := ""
	ret := make([]string, 0)

	if len(nums) == 0 {
		return ret
	}

	start, end := 0, 0
	for start < len(nums) {
		for cur := start + 1; cur < len(nums); cur++ {
			if nums[cur]-nums[cur-1] != 1 {
				// 找到了上一段
				rangeStr = toRang(nums[start], nums[end])
				ret = append(ret, rangeStr)
				start, end = cur, cur
				break
			} else {
				end = cur
			}
		}
		if end == len(nums)-1 {
			break
		}
	}
	rangeStr = toRang(nums[start], nums[end])
	ret = append(ret, rangeStr)
	return ret
}

func toRang(start, end int) string {
	tmpStr := ""
	if start == end {
		tmpStr = strconv.Itoa(start)
	} else {
		tmpStr = fmt.Sprintf("%d->%d", start, end)
	}
	return tmpStr
}
