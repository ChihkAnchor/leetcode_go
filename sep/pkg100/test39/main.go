package main

import "fmt"

func main() {
	candidates := []int{2, 3, 6, 7}
	target := 7
	// candidates := []int{2, 3, 5}
	// target := 8
	res := combinationSum(candidates, target)
	fmt.Println(res)
}

func combinationSum(candidates []int, target int) [][]int {
	res := make([][]int, 0)
	cur := make([]int, 0)
	var backtrack func(candidates []int, target int, cur []int, sum int, idx int)
	backtrack = func(candidates []int, target int, cur []int, sum int, idx int) {
		if sum > target {
			return
		}
		if sum == target {
			temp := make([]int, len(cur))
			copy(temp, cur)
			res = append(res, temp)
		}
		for i := idx; i < len(candidates); i++ {
			// add
			cur = append(cur, candidates[i])
			// backtrack
			backtrack(candidates, target, cur, sum+candidates[i], i)
			// remove
			cur = cur[:len(cur)-1]
		}
	}
	backtrack(candidates, target, cur, 0, 0)
	return res
}
