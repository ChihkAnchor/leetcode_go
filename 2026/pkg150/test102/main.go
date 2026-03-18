package main

import "fmt"

/**
给你二叉树的根节点 root ，返回其节点值的 层序遍历 。 （即逐层地，从左到右访问所有节点）。
*/

func main() {
	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val: 2,
			Left: &TreeNode{
				Val: 4,
			},
			Right: &TreeNode{
				Val: 5,
				Right: &TreeNode{
					Val: 7,
				},
			},
		},
		Right: &TreeNode{
			Val: 3,
		},
	}
	orders := levelOrder(root)
	for _, order := range orders {
		fmt.Println(order)
	}
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func levelOrder(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}
	levelNodes := make([]*TreeNode, 0)
	ret := make([][]int, 0)
	levelNodes = append(levelNodes, root)
	for len(levelNodes) != 0 {
		nextLevel := make([]*TreeNode, 0)
		levelVal := make([]int, 0)
		for _, node := range levelNodes {
			levelVal = append(levelVal, node.Val)
			if node.Left != nil {
				nextLevel = append(nextLevel, node.Left)
			}
			if node.Right != nil {
				nextLevel = append(nextLevel, node.Right)
			}
		}
		ret = append(ret, levelVal)
		levelNodes = nextLevel
	}
	return ret
}
