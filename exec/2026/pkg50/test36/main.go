package main

/**
有效数独

请你判断一个 9 x 9 的数独是否有效。只需要 根据以下规则 ，验证已经填入的数字是否有效即可。
数字 1-9 在每一行只能出现一次。
数字 1-9 在每一列只能出现一次。
数字 1-9 在每一个以粗实线分隔的 3x3 宫内只能出现一次。（请参考示例图）
*/

func main() {

}

func isValidSudoku(board [][]byte) bool {
	// 校验行是否满足
	for i := 0; i < 9; i++ {
		dupMap := make(map[byte]bool)
		for j := 0; j < 9; j++ {
			if board[i][j] != '.' {
				if _, ok := dupMap[board[i][j]]; ok {
					return false
				}
				dupMap[board[i][j]] = true
			}
		}
	}

	// 校验列是否满足
	for i := 0; i < 9; i++ {
		dupMap := make(map[byte]bool)
		for j := 0; j < 9; j++ {
			if board[j][i] != '.' {
				if _, ok := dupMap[board[j][i]]; ok {
					return false
				}
				dupMap[board[j][i]] = true
			}
		}
	}

	// 3x3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			dupMap := make(map[byte]bool)
			x, y := 3*i, 3*j
			for m := x; m < x+3; m++ {
				for n := y; n < y+3; n++ {
					chara := board[m][n]
					if chara != '.' {
						if _, ok := dupMap[chara]; ok {
							return false
						}
						dupMap[chara] = true
					}
				}
			}
		}
	}
	return true
}
