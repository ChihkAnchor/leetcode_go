package main

import "fmt"

/**
给你一个整数数组 prices ，其中 prices[i] 表示某支股票第 i 天的价格。
在每一天，你可以决定是否购买和/或出售股票。你在任何时候 最多 只能持有 一股 股票。然而，你可以在 同一天 多次买卖该股票，但要确保你持有的股票不超过一股。
返回 你能获得的 最大 利润 。

输入：prices = [7,1,5,3,6,4]
输出：7
解释：在第 2 天（股票价格 = 1）的时候买入，在第 3 天（股票价格 = 5）的时候卖出, 这笔交易所能获得利润 = 5 - 1 = 4。
随后，在第 4 天（股票价格 = 3）的时候买入，在第 5 天（股票价格 = 6）的时候卖出, 这笔交易所能获得利润 = 6 - 3 = 3。
最大总利润为 4 + 3 = 7 。
*/

func main() {
	prices := []int{7, 1, 5, 3, 6, 4}
	profit := maxProfit(prices)
	fmt.Println(profit)
}

func maxProfit(prices []int) int {
	// 某一天有两种决策，手上有股票或者没有股票，dp[0][i] 表示第i天没有股票，dp[1][i] 表示第i天有股票
	// 如果这天手上没有股票，可以是前一天没有股票今天维持没有股票的状态，也可以是前一天有股票今天卖掉了 dp[0][i] = max(dp[0][i-1], dp[1][i-1]+price[i])
	// 如果这天手上有股票，可以是前一天有股票今天维持有股票的状态，也可以是前一天没有股票，今年买入了 dp[1][i] = max(dp[0][i-1]-price[i], dp[1][i-1])
	dp := make([][]int, 2)
	for i := range dp {
		dp[i] = make([]int, len(prices))
	}
	dp[0][0] = 0
	dp[1][0] = -prices[0]
	for i := 1; i < len(prices); i++ {
		dp[0][i] = maxInt(dp[0][i-1], dp[1][i-1]+prices[i])
		dp[1][i] = maxInt(dp[0][i-1]-prices[i], dp[1][i-1])
	}
	return dp[0][len(prices)-1]
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
