package main

import "fmt"

/**
给定两个整数数组 inorder 和 postorder ，其中 inorder 是二叉树的中序遍历， postorder 是同一棵树的后序遍历，请你构造并返回这颗 二叉树 。
*/

func main() {
	inorder := []int{9, 3, 15, 20, 7}
	postorder := []int{9, 15, 7, 20, 3}
	tree := buildTree(inorder, postorder)
	fmt.Println(tree.Val)
	fmt.Println(tree.Left.Val, tree.Right.Val)
	fmt.Println(tree.Right.Left.Val, tree.Right.Right.Val)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(inorder []int, postorder []int) *TreeNode {
	// 中序：左根右
	// 后序：左右根
	if len(postorder) == 0 {
		return nil
	}
	length := len(postorder)
	rootVal := postorder[length-1]
	tn := &TreeNode{
		Val: rootVal,
	}
	rootIdx := 0
	for idx, value := range inorder {
		if rootVal == value {
			rootIdx = idx
		}
	}
	tn.Left = buildTree(inorder[0:rootIdx], postorder[0:rootIdx])
	tn.Right = buildTree(inorder[rootIdx+1:], postorder[rootIdx:length-1])
	return tn
}
