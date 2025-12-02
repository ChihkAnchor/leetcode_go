package main

import "fmt"

/**
给你二叉树的根结点 root ，请你将它展开为一个单链表：

展开后的单链表应该同样使用 TreeNode ，其中 right 子指针指向链表中下一个结点，而左子指针始终为 null 。
展开后的单链表应该与二叉树 先序遍历 顺序相同。
*/

func main() {
	root := &TreeNode{Val: 1,
		Left: &TreeNode{Val: 2,
			Left:  &TreeNode{Val: 3},
			Right: &TreeNode{Val: 4},
		},
		Right: &TreeNode{Val: 5,
			Right: &TreeNode{Val: 6},
		},
	}
	flatten(root)
	for root != nil {
		fmt.Println(root.Val)
		root = root.Right
	}
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func flatten(root *TreeNode) {
	if root == nil {
		return
	}
	flatten2(root)
}

func flatten2(root *TreeNode) *TreeNode {
	if root != nil && root.Left == nil && root.Right == nil {
		return root
	}

	// 把左子树flatten
	var oldLeft = root.Left
	var oldRight = root.Right
	newLeftLast := root
	if root.Left != nil {
		root.Left = nil
		leftTree := flatten2(oldLeft)
		root.Right = leftTree
		tmp := leftTree
		for tmp.Right != nil {
			tmp = tmp.Right
		}
		newLeftLast = tmp
	}
	// 把右子树flatten
	if oldRight != nil {
		rightTree := flatten2(oldRight)
		newLeftLast.Right = rightTree
	}

	return root
}
