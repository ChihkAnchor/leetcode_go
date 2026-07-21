package main

import "fmt"

func main() {
	nums := []int{1, 2, 3}
	res := permute(nums)
	fmt.Println(res)
}

func permute(nums []int) [][]int {
	res := [][]int{}
	cur := make([]int, 0)
	visited := make(map[int]bool)
	var backtrack func([]int, map[int]bool)

	backtrack = func(cur []int, visited map[int]bool) {
		if len(cur) == len(nums) {
			temp := make([]int, len(cur))
			copy(temp, cur)
			res = append(res, temp)
			return
		}
		for i := 0; i < len(nums); i++ {
			if val, _ := visited[i]; val {
				continue
			}
			// add
			visited[i] = true
			cur = append(cur, nums[i])
			// backtrack
			backtrack(cur, visited)
			// remove
			visited[i] = false
			cur = cur[:len(cur)-1]
		}
	}
	backtrack(cur, visited)
	return res
}
