package main

import "fmt"

/**
给定一个二叉树, 找到该树中两个指定节点的最近公共祖先。
百度百科中最近公共祖先的定义为：“对于有根树 T 的两个节点 p、q，最近公共祖先表示为一个节点 x，满足 x 是 p、q 的祖先且 x 的深度尽可能大（一个节点也可以是它自己的祖先）。”
*/

func main() {
	root := &TreeNode{Val: 1}
	left := &TreeNode{Val: 2}
	root.Left = left
	ancestor := lowestCommonAncestor(root, root, left)
	fmt.Println(ancestor.Val)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	left := lowestCommonAncestor(root.Left, p, q)
	right := lowestCommonAncestor(root.Right, p, q)
	// 都命中了，返回根节点
	if left != nil && right != nil {
		return root
	}
	if root == p || root == q {
		// 说明全部命中了某一个
		return root
	}
	// 如果都没有命中
	if left == nil && right == nil {
		return nil
	}
	if left == nil {
		return right
	}
	return left
}
