package main

import (
	"fmt"
	"math"
	"sort"
)

/**
在二维空间中有许多球形气球，对于每个气球，给出的输入是水平方向上的开始和结束坐标[Xstart,Xend] 。由于是水平方向，y 坐标无关紧要，因此只需关注 x 坐标的范围。
一支弓箭可以沿着x 轴从不同点完全垂直地射出。如果一支箭在 x 处射出，且满足Xstart ≤x≤ Xend，则该气球会被引爆。弓箭可以无限飞行，一旦射出，会引爆所有路径上遇到的气球。
目标：找到引爆所有气球所需的最小弓箭数量。

示例
输入: points = [[10,16],[2,8],[1,6],[7,12]]
输出: 2
解释:
第一支箭在x=6 射出，引爆 [2,8] 和 [1,6]。
第二支箭在x=11 射出，引爆 [10,16] 和 [7,12]。


这道题本质上是区间重叠问题。我们要寻找最少的点，使得每个区间内至少包含一个点。
*/

func main() {
	points := [][]int{{-2147483648, 2147483647}}
	arrowShots := findMinArrowShots(points)
	fmt.Println(arrowShots)
}

func findMinArrowShots(points [][]int) int {
	ans := 0
	arrow := math.MinInt
	sort.Slice(points, func(i, j int) bool {
		return points[i][1] < points[j][1]
	})
	for i := 0; i < len(points); i++ {
		start, end := points[i][0], points[i][1]
		if start > arrow {
			arrow = end
			ans++
		}
	}
	return ans
}
