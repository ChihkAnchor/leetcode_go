package main

import "fmt"

/**
给定一个二叉树的 根节点 root，想象自己站在它的右侧，按照从顶部到底部的顺序，返回从右侧所能看到的节点值。
*/

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func main() {
	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val: 2,
		},
		Right: &TreeNode{
			Val: 3,
			Left: &TreeNode{
				Val: 5,
			},
		},
	}
	view := rightSideView(root)
	fmt.Println(view)
}

func rightSideView(root *TreeNode) []int {
	ret := make([]int, 0)
	if root == nil {
		return ret
	}
	levelNodes := make([]*TreeNode, 0)
	levelNodes = append(levelNodes, root)
	// 遍历levelNodes
	for len(levelNodes) > 0 {
		nextLevelNodes := make([]*TreeNode, 0)
		for i := 0; i < len(levelNodes); i++ {
			curNode := levelNodes[i]
			if i == len(levelNodes)-1 {
				ret = append(ret, curNode.Val)
			}
			if curNode.Left != nil {
				nextLevelNodes = append(nextLevelNodes, curNode.Left)
			}
			if curNode.Right != nil {
				nextLevelNodes = append(nextLevelNodes, curNode.Right)
			}
		}
		levelNodes = nextLevelNodes
	}
	return ret
}
