package main

func generateParenthesis(n int) []string {
	res := make([]string, 0)
	cur := ""
	var backtrack func(int, int, string)
	backtrack = func(left, right int, cur string) {
		if len(cur) == 2*n {
			res = append(res, cur)
			return
		}
		// add
		if left < n {
			backtrack(left+1, right, cur+"(")
		}
		if right < n && right < left {
			backtrack(left, right+1, cur+")")
		}
	}

	backtrack(0, 0, cur)
	return res
}
