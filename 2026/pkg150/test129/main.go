package main

import "fmt"

/**
给你一个二叉树的根节点 root ，树中每个节点都存放有一个 0 到 9 之间的数字。
每条从根节点到叶节点的路径都代表一个数字：
例如，从根节点到叶节点的路径 1 -> 2 -> 3 表示数字 123 。
计算从根节点到叶节点生成的 所有数字之和 。
叶节点 是指没有子节点的节点。

输入：root = [1,2,3]
输出：25
解释：
从根到叶子节点路径 1->2 代表数字 12
从根到叶子节点路径 1->3 代表数字 13
因此，数字总和 = 12 + 13 = 25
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
		},
	}
	numbers := sumNumbers(root)
	fmt.Println(numbers)
}

func sumNumbers(root *TreeNode) int {
	if root == nil {
		return 0
	}
	ret := make([]int, 0)
	dfs(root, 0, &ret)
	sum := 0
	for _, n := range ret {
		fmt.Println("==> ", n)
		sum += n
	}
	return sum
}

func dfs(root *TreeNode, prevSum int, nums *[]int) {
	if root.Left == nil && root.Right == nil {
		// 说明是子节点，需要把数字存到nums中
		tmp := prevSum*10 + root.Val
		*nums = append(*nums, tmp)
		return
	}
	if root.Left != nil {
		dfs(root.Left, prevSum*10+root.Val, nums)
	}
	if root.Right != nil {
		dfs(root.Right, prevSum*10+root.Val, nums)
	}
	return
}
