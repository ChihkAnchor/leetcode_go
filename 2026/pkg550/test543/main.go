package main

/**
给你一棵二叉树的根节点，返回该树的 直径 。
二叉树的 直径 是指树中任意两个节点之间最长路径的 长度 。这条路径可能经过也可能不经过根节点 root 。
两节点之间路径的 长度 由它们之间边数表示。
*/

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func diameterOfBinaryTree(root *TreeNode) int {
	// 记录左右子树最大深度，直径就是左右子树的深度和
	maxDiameter := 0
	var depth func(root *TreeNode) int
	depth = func(root *TreeNode) int {
		if root == nil {
			return 0
		}
		ldp := depth(root.Left)
		rdp := depth(root.Right)
		// 经过当前节点的最长路径
		if ldp+rdp > maxDiameter {
			maxDiameter = ldp + rdp
		}
		return maxInt(ldp, rdp) + 1
	}
	depth(root)
	return maxDiameter
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
