package main

import (
	"fmt"
	"math"
)

/**
二叉树中的 路径 被定义为一条节点序列，序列中每对相邻节点之间都存在一条边。同一个节点在一条路径序列中 至多出现一次 。该路径 至少包含一个 节点，且不一定经过根节点。

路径和 是路径中各节点值的总和。

给你一个二叉树的根节点 root ，返回其 最大路径和 。
*/

func main() {
	//root := &TreeNode{Val: -10}
	//root.Left = &TreeNode{Val: 9}
	//root.Right = &TreeNode{Val: 20}
	//root.Right.Left = &TreeNode{Val: 15}
	//root.Right.Right = &TreeNode{Val: 7}
	root := &TreeNode{
		Val: 2,
		Left: &TreeNode{
			Val: -1,
		},
	}
	fmt.Println("最大路径和:", maxPathSum(root))
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// maxPathSum 主函数
func maxPathSum(root *TreeNode) int {
	// 初始化为最小整数，防止树中全是负数的情况
	maxSum := math.MinInt32

	// 定义递归函数
	var maxGain func(node *TreeNode) int
	maxGain = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		// 1. 递归计算左右子树的最大贡献值
		// 如果子树的贡献是负数，则取 0（表示不选该子树）
		leftGain := max(maxGain(node.Left), 0)
		rightGain := max(maxGain(node.Right), 0)

		// 2. 计算以当前节点为“顶点”的路径和（分叉路径）
		// 这种路径不能返回给父节点，但可以用来更新全局最大值
		currentPathSum := node.Val + leftGain + rightGain

		// 更新全局最大路径和
		maxSum = max(maxSum, currentPathSum)

		// 3. 返回给父节点的最大贡献值（只能选一边）
		// 只能走左边或者右边，加上当前节点的值
		return node.Val + max(leftGain, rightGain)
	}

	maxGain(root)
	return maxSum
}

// 辅助函数：求两个整数的最大值
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
