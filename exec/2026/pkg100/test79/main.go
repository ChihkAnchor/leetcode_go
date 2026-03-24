package main

import "fmt"

/**
给定一个 m x n 二维字符网格 board 和一个字符串单词 word 。如果 word 存在于网格中，返回 true ；否则，返回 false 。
单词必须按照字母顺序，通过相邻的单元格内的字母构成，其中“相邻”单元格是那些水平相邻或垂直相邻的单元格。同一个单元格内的字母不允许被重复使用。

输入：board = [['A','B','C','E'],['S','F','C','S'],['A','D','E','E']], word = "ABCCED"
输出：true
*/

func main() {
	//board1 := [][]byte{{'A', 'B', 'C', 'E'}, {'S', 'F', 'C', 'S'}, {'A', 'D', 'E', 'E'}}
	//word1 := "ABCCED"
	//word2 := "SEE"
	board := [][]byte{{'a', 'b'}}
	word := "ba"
	res := exist(board, word)
	fmt.Println(res)
}

func exist(board [][]byte, word string) bool {
	if len(board) == 0 || len(board[0]) == 0 {
		return false
	}
	row, col := len(board), len(board[0])

	// 定义回溯函数
	// i, j: 当前坐标
	// idx: 当前需要匹配的单词索引 (word[idx])
	var backtrack func(i, j, idx int) bool

	backtrack = func(i, j, idx int) bool {
		// 1. 终止条件：如果已经匹配完所有字符
		if idx == len(word) {
			return true
		}

		// 2. 边界检查 & 字符匹配检查 (必须先做这个，防止越界 Panic)
		if i < 0 || i >= row || j < 0 || j >= col || board[i][j] != word[idx] {
			return false
		}

		// 3. 标记当前节点已访问
		// 技巧：临时修改 board 的值为一个不会出现在 word 中的字符，比如 '#'
		temp := board[i][j]
		board[i][j] = '#'

		// 4. 向四个方向递归
		// 只要有一个方向返回 true，整体就是 true
		found := backtrack(i+1, j, idx+1) ||
			backtrack(i-1, j, idx+1) ||
			backtrack(i, j+1, idx+1) ||
			backtrack(i, j-1, idx+1)

		// 5. 回溯：撤销标记，恢复原状 (非常重要，否则影响其他路径的搜索)
		board[i][j] = temp

		return found
	}

	// 遍历每个格子作为起点
	for i := 0; i < row; i++ {
		for j := 0; j < col; j++ {
			// 优化：只有首字母匹配才开始递归
			if board[i][j] == word[0] {
				if backtrack(i, j, 0) {
					return true
				}
			}
		}
	}

	return false
}
