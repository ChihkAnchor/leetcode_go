package main

import "fmt"

/**
给定一个二叉树的根节点 root ，返回 它的 中序 遍历 。
*/

func main() {
	head := &TreeNode{
		Val: 1,
		Right: &TreeNode{
			Val: 2,
			Left: &TreeNode{
				Val: 3,
			},
		},
	}
	ret := inorderTraversal(head)
	fmt.Println(ret)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func inorderTraversal(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}
	ret := make([]int, 0)
	left := inorderTraversal(root.Left)
	right := inorderTraversal(root.Right)
	ret = append(ret, left...)
	ret = append(ret, root.Val)
	ret = append(ret, right...)
	return ret
}
