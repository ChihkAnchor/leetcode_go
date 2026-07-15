package main

func letterCombinations(digits string) []string {
	keyMap := make(map[byte]string)
	keyMap['2'] = "abc"
	keyMap['3'] = "def"
	keyMap['4'] = "ghi"
	keyMap['5'] = "jkl"
	keyMap['6'] = "mno"
	keyMap['7'] = "pqrs"
	keyMap['8'] = "tuv"
	keyMap['9'] = "wxyz"
	res := make([]string, 0)
	cur := make([]byte, 0)
	var backtrack func(int, []byte)
	backtrack = func(idx int, cur []byte) {
		if idx == len(digits) {
			tmp := make([]byte, len(digits))
			copy(tmp, cur)
			res = append(res, string(tmp))
			return
		}
		str := keyMap[digits[idx]]
		for j := 0; j < len(str); j++ {
			// 选择
			cur = append(cur, str[j])
			// 回溯
			backtrack(idx+1, cur)
			// 取消选择
			cur = cur[:len(cur)-1]
		}

	}
	backtrack(0, cur)
	return res
}
