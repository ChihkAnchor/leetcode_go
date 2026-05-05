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
	root := &TreeNode{Val: -10}
	root.Left = &TreeNode{Val: 9}
	root.Right = &TreeNode{Val: 20}
	root.Right.Left = &TreeNode{Val: 15}
	root.Right.Right = &TreeNode{Val: 7}

	//root := &TreeNode{
	//	Val: 2,
	//	Left: &TreeNode{
	//		Val: -1,
	//	},
	//}

	//root := &TreeNode{
	//	Val:   1,
	//	Left:  &TreeNode{Val: 2},
	//	Right: &TreeNode{Val: 3},
	//}
	fmt.Println("最大路径和:", maxPathSum(root))
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// maxPathSum 主函数
func maxPathSum(root *TreeNode) int {
	// 最大路径和，把当前节点及左右子节点中的最大值 相加返回
	result := math.MinInt
	var bfs func(root *TreeNode) int
	bfs = func(root *TreeNode) int {
		if root == nil {
			return 0
		}
		// 查找左子树、右子树的路径和，并在其中选择较大值返回，贡献给上层节点
		leftsum := mymax(bfs(root.Left), 0)
		rightsum := mymax(bfs(root.Right), 0)
		// 确认当前路径是否是最大路径，如果时记录下来
		curPath := root.Val + leftsum + rightsum
		if curPath > result {
			result = curPath
		}
		return root.Val + max(leftsum, rightsum)
	}
	bfs(root)
	return result
}

func mymax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
