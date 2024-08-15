package main

import "fmt"

/**
给定一个二叉树的 根节点 root，想象自己站在它的右侧，按照从顶部到底部的顺序，返回从右侧所能看到的节点值。
*/

func main() {
	n1 := new(TreeNode)
	n1.Val = 1
	n2 := new(TreeNode)
	n2.Val = 2
	n3 := new(TreeNode)
	n3.Val = 3
	n4 := new(TreeNode)
	n4.Val = 4
	n5 := new(TreeNode)
	n5.Val = 5
	n1.Left = n2
	n1.Right = n3
	n2.Right = n5
	n3.Right = n4

	// n1 := new(TreeNode)
	// n1.Val = 1
	// n3 := new(TreeNode)
	// n3.Val = 3
	// n1.Right = n3
	view := rightSideView(n1)
	fmt.Println(view)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func rightSideView(root *TreeNode) []int {
	// 层次遍历，返回最后一个节点的值
	if root == nil {
		return nil
	}

	allRet := make([][]int, 0)
	levelNodes := make([]*TreeNode, 0)
	levelNodes = append(levelNodes, root)
	for len(levelNodes) != 0 {
		nextLevel := make([]*TreeNode, 0)
		tmpRet := make([]int, 0)
		for i := 0; i < len(levelNodes); i++ {
			curNode := levelNodes[i]
			tmpRet = append(tmpRet, curNode.Val)
			if curNode.Left != nil {
				nextLevel = append(nextLevel, curNode.Left)
			}
			if curNode.Right != nil {
				nextLevel = append(nextLevel, curNode.Right)
			}
			if i == len(levelNodes)-1 {
				levelNodes = nextLevel
				allRet = append(allRet, tmpRet)
				tmpRet = make([]int, 0)
				break
			}
		}
	}

	ret := make([]int, len(allRet))
	for i := 0; i < len(allRet); i++ {
		ret[i] = allRet[i][len(allRet[i])-1]
	}
	return ret
}
