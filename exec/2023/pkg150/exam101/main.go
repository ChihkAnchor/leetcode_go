package main

import "fmt"

/**
给你一个二叉树的根节点 root ， 检查它是否轴对称。
*/

func main() {
	n1 := new(TreeNode)
	n1.Val = 1
	n2 := new(TreeNode)
	n2.Val = 2
	n3 := new(TreeNode)
	n3.Val = 1
	n2.Left = n1
	n2.Right = n3
	symmetric := isSymmetric(n2)
	fmt.Println(symmetric)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isSymmetric(root *TreeNode) bool {
	if root == nil {
		return true
	}
	return isRevers(root.Left, root.Right)
}

func isRevers(left, right *TreeNode) bool {
	if left == nil && right == nil {
		return true
	}
	if left == nil || right == nil {
		return false
	}
	if left.Val != right.Val {
		return false
	}
	return isRevers(left.Left, right.Right) && isRevers(left.Right, right.Left)
}
