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
	result := 0
	cnt := 0
	var dfs func(node *TreeNode) bool // 返回 bool 表示是否已找到
	dfs = func(node *TreeNode) bool {
		if node == nil {
			return false
		}
		// 1. 先找左边
		if dfs(node.Left) {
			return true // 如果左边找到了，直接层层返回，不再执行后面代码
		}
		// 2. 处理当前
		cnt++
		if cnt == k {
			result = node.Val
			return true // 找到了，返回 true 通知上层停止
		}
		// 3. 再找右边
		return dfs(node.Right)
	}
	dfs(root)
	return result
}
