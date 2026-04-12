package main

import "fmt"

/**
给定一个二叉搜索树的根节点 root ，和一个整数 k ，请你设计一个算法查找其中第 k 小的元素（k 从 1 开始计数）。
*/

func main() {
	root := &TreeNode{
		Val: 3,
		Left: &TreeNode{
			Val: 1,
			Right: &TreeNode{
				Val: 2,
			},
		},
		Right: &TreeNode{
			Val: 4,
		},
	}
	smallest := kthSmallest(root, 2)
	fmt.Println(smallest)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func kthSmallest(root *TreeNode, k int) int {
	cnt := 0
	result := 0
	var midOrder func(root *TreeNode)
	midOrder = func(root *TreeNode) {
		if root == nil {
			return
		}
		midOrder(root.Left)
		cnt++
		if cnt == k {
			result = root.Val
		}
		midOrder(root.Right)
	}
	midOrder(root)
	return result
}
