package main

import "fmt"

/**
给定两个整数数组 preorder 和 inorder ，其中 preorder 是二叉树的先序遍历， inorder 是同一棵树的中序遍历，请构造二叉树并返回其根节点。

输入: preorder = [3,9,20,15,7], inorder = [9,3,15,20,7]
输出: [3,9,20,null,null,15,7]
*/

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// 构建二叉树
func buildTree(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}
	root := &TreeNode{Val: preorder[0]}
	rootIdx := 0
	for i := 0; i < len(inorder); i++ {
		if inorder[i] == root.Val {
			// 找到了root
			rootIdx = i
			break
		}
	}
	inorderleft := inorder[0:rootIdx]
	inorderright := inorder[rootIdx+1:]
	leftLen := len(inorderleft)
	preorderleft := preorder[1 : leftLen+1]
	preorderright := preorder[leftLen+1:]
	leftTree := buildTree(preorderleft, inorderleft)
	rightTree := buildTree(preorderright, inorderright)
	root.Left = leftTree
	root.Right = rightTree
	return root
}

// 层序打印树
func levelOrder(root *TreeNode) []interface{} {
	if root == nil {
		return nil
	}
	res := []interface{}{}
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node != nil {
			res = append(res, node.Val)
			queue = append(queue, node.Left)
			queue = append(queue, node.Right)
		} else {
			res = append(res, nil)
		}
	}
	// 去掉末尾多余的 nil
	for len(res) > 0 && res[len(res)-1] == nil {
		res = res[:len(res)-1]
	}
	return res
}

func main() {
	preorder := []int{3, 9, 20, 15, 7}
	inorder := []int{9, 3, 15, 20, 7}
	root := buildTree(preorder, inorder)
	fmt.Println(levelOrder(root)) // [3 9 20 <nil> <nil> 15 7]
}
