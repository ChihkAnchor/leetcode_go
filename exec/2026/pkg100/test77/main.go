package main

import "fmt"

/*
*
给定两个整数 n 和 k，返回范围 [1, n] 中所有可能的 k 个数的组合。

你可以按 任何顺序 返回答案。
*/
func main() {
	result := combine(4, 2)
	fmt.Println(result)
}

func combine(n int, k int) [][]int {
	result := make([][]int, 0)
	path := make([]int, 0)

	// 回溯
	var backtrack func(pos int)
	backtrack = func(pos int) {
		// 如果满足了k个元素，保存起来
		if len(path) == k {
			tmp := make([]int, k)
			copy(tmp, path)
			result = append(result, tmp)
			return
		}
		// 如果没有满足条件，那就选择一个节点进行递归，递归完成后，把已经递归的路径进行回溯，探索其他路径
		for i := pos; i <= n-(k-len(path)); i++ {
			//for i := pos; i <= n; i++ {
			path = append(path, i)
			length := len(path)
			backtrack(i + 1)
			path = path[:length-1]
		}
	}
	backtrack(1)
	return result
}
