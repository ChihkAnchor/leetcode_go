package main

import "fmt"

/**
给你一棵 完全二叉树 的根节点 root ，求出该树的节点个数。

完全二叉树 的定义如下：在完全二叉树中，除了最底层节点可能没填满外，其余每层节点数都达到最大值，并且最下面一层的节点都集中在该层最左边的若干位置。若最底层为第 h 层（从第 0 层开始），则该层包含 1~ 2h 个节点。
*/

func main() {
	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val: 2,
			Left: &TreeNode{
				Val: 4,
			},
		},
		Right: &TreeNode{
			Val: 3,
		},
	}
	cnt := countNodes(root)
	fmt.Println(cnt)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func countNodes(root *TreeNode) int {
	if root == nil {
		return 0
	}
	left := countNodes(root.Left)
	right := countNodes(root.Right)
	return 1 + left + right
}

func countNodes2(root *TreeNode) int {
	// 将树转换为数组，最后返回数组的长度
	if root == nil {
		return 0
	}
	nodes := make([]*TreeNode, 0)
	levelNode := make([]*TreeNode, 0)
	levelNode = append(levelNode, root)
	nodes = append(nodes, root)
	for len(levelNode) != 0 {
		nextLevel := make([]*TreeNode, 0)
		for i := 0; i < len(levelNode); i++ {
			cur := levelNode[i]
			if cur.Left != nil {
				nextLevel = append(nextLevel, cur.Left)
				nodes = append(nodes, cur.Left)
			}
			if cur.Right != nil {
				nextLevel = append(nextLevel, cur.Right)
				nodes = append(nodes, cur.Right)
			}
		}
		levelNode = nextLevel
	}
	return len(nodes)
}
