package main

import "fmt"

/**
给你一个二叉树的根节点 root ， 检查它是否轴对称。
*/

func main() {
	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val: 2,
		},
		Right: &TreeNode{
			Val: 2,
		},
	}
	ret := isSymmetric(root)
	fmt.Println(ret)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isSymmetric(root *TreeNode) bool {
	return isSymmetricSubTree(root.Left, root.Right)
}

func isSymmetricSubTree(left, right *TreeNode) bool {
	if left == nil && right == nil {
		return true
	}
	if left == nil || right == nil {
		return false
	}
	if left.Val != right.Val {
		return false
	}
	return isSymmetricSubTree(left.Left, right.Right) && isSymmetricSubTree(left.Right, right.Left)
}
