package main

import "fmt"

/*
*
给你两个单词 word1 和 word2， 请返回将 word1 转换成 word2 所使用的最少操作数  。

你可以对一个单词进行如下三种操作：

插入一个字符
删除一个字符
替换一个字符
*/
func main() {
	word1 := "a"
	word2 := "a"
	distance := minDistance(word1, word2)
	fmt.Println(distance)
}

func minDistance(word1 string, word2 string) int {
	// 动态规划，dp[i][j]表示，word1的前i个位置，到word2的前j个位置，需要的操作数
	// 初始条件，在最开始位置设置空字符串，表示从word1的空串到word2的某一个字符
	// 状态转移方程：如果word1[i] == word2[j] 说明dp[i][j]==dp[i-1][j-1]
	// 如果word1[i] != word2[j], 说明word1需要经过插入删除替换中的一种变换到word2
	// 也就是，dp[i][j] = min(dp[i-1][j], dp[i-1][j-1], dp[i][j-1])

	dp := make([][]int, len(word1)+1)
	for i := 0; i <= len(word1); i++ {
		dp[i] = make([]int, len(word2)+1)
	}
	// 初始条件赋值
	for i := 0; i <= len(word2); i++ {
		dp[0][i] = i
	}
	for i := 0; i <= len(word1); i++ {
		dp[i][0] = i
	}
	// 状态转移
	for i := 1; i <= len(word1); i++ {
		for j := 1; j <= len(word2); j++ {
			if word1[i-1] == word2[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				dp[i][j] = min(dp[i-1][j], dp[i-1][j-1], dp[i][j-1]) + 1
			}
		}
	}
	return dp[len(word1)][len(word2)]
}

func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	} else {
		if b < c {
			return b
		}
		return c
	}
}
