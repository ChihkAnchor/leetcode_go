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
	var ret []int
	if root == nil {
		return ret
	}
	// 层次遍历，获取每一层的最后一个节点，加入到ret数组中
	levelNode := make([]*TreeNode, 0)
	levelNode = append(levelNode, root)
	for len(levelNode) != 0 {
		nextLevel := make([]*TreeNode, 0)
		for i := 0; i < len(levelNode); i++ {
			cur := levelNode[i]
			// 把每层节点的子节点记录下来
			if cur.Left != nil {
				nextLevel = append(nextLevel, cur.Left)
			}
			if cur.Right != nil {
				nextLevel = append(nextLevel, cur.Right)
			}
			// 如果是最后一个节点，记录试图值
			if i == len(levelNode)-1 {
				ret = append(ret, cur.Val)
			}
		}
		levelNode = nextLevel
	}
	return ret
}
