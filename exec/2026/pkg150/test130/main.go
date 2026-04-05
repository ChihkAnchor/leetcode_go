package main

/**
给你一个 m x n 的矩阵 board ，由若干字符 'X' 和 'O' 组成，捕获 所有 被围绕的区域：

连接：一个单元格与水平或垂直方向上相邻的单元格连接。
区域：连接所有 'O' 的单元格来形成一个区域。
围绕：如果一个区域中的所有 'O' 单元格都不在棋盘的边缘，则该区域被包围。这样的区域 完全 被 'X' 单元格包围。
通过 原地 将输入矩阵中的所有 'O' 替换为 'X' 来 捕获被围绕的区域。你不需要返回任何值。
*/

func solve(board [][]byte) {
	// 查找边界上以及与边界相连的o元素，然后将其进行标记，然后整体遍历数组，如果遇到没有标记的o将其改为x即可
	if board == nil || len(board) == 0 {
		return
	}
	row, col := len(board), len(board[0])
	// 对边界进行标记
	marker := markBoarder(board, row, col)
	for i := 0; i < row; i++ {
		for j := 0; j < col; j++ {
			if board[i][j] == 'O' && marker[i][j] != 1 {
				board[i][j] = 'X'
			}
		}
	}
}

func markBoarder(board [][]byte, row, col int) [][]int {
	// 默认是0，没有访问过，-1访问过但是不进行标记，1访问过并且进行标记为不可清除的区域
	marker := make([][]int, row)
	for i := 0; i < row; i++ {
		marker[i] = make([]int, col)
	}
	dirs := [][]int{
		{0, 1},
		{0, -1},
		{1, 0},
		{-1, 0},
	}
	var dfs func(board [][]byte, i int, j int)
	dfs = func(board [][]byte, i, j int) {
		if i < 0 || i >= row || j < 0 || j >= col {
			return
		}
		if marker[i][j] != 0 {
			return
		}
		if board[i][j] == 'O' {
			marker[i][j] = 1
		} else {
			return
		}
		for _, dir := range dirs {
			dfs(board, i+dir[0], j+dir[1])
		}
	}
	for i := 0; i < row; i++ {
		dfs(board, i, 0)
		dfs(board, i, col-1)
	}
	for j := 0; j < col; j++ {
		dfs(board, 0, j)
		dfs(board, row-1, j)
	}

	return marker
}
