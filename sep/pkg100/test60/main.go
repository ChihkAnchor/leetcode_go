package main

func getPermutation(n int, k int) string {
	cnt := 0
	visited := make([]bool, n)
	var backtrack func(idx int, cur []byte)
	res := ""

	backtrack = func(idx int, cur []byte) {
		if idx == n {
			cnt++
			if cnt == k {
				res = string(cur)
			}
			return
		}
		for i := 0; i < n; i++ {
			if visited[i] {
				continue
			}
			// add
			visited[i] = true
			// backtrack

			backtrack(idx+1, append(cur, byte(i+'1')))
			// remove
			visited[i] = false
		}
	}

	backtrack(0, []byte{})
	return res
}
