package main

/*
*
给你一棵二叉树的根节点 root ，翻转这棵二叉树，并返回其根节点。
*/
func main() {
	n1 := new(TreeNode)
	n1.Val = 1
	n2 := new(TreeNode)
	n2.Val = 2
	n3 := new(TreeNode)
	n3.Val = 3
	n2.Left = n1
	n2.Right = n3
	invertTree(n2)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func invertTree(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	left := root.Left
	right := root.Right
	root.Right = invertTree(left)
	root.Left = invertTree(right)
	return root
}
