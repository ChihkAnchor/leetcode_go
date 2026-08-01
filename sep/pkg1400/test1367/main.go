package main

type ListNode struct {
	Val  int
	Next *ListNode
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isSubPath(head *ListNode, root *TreeNode) bool {
	if head == nil {
		return true
	}
	if root == nil {
		return false
	}
	// 从当前节点尝试严格匹配
	if root.Val == head.Val {
		if match(head.Next, root.Left) || match(head.Next, root.Right) {
			return true
		}
	}
	// 当前节点不行，去子树里找新起点
	return isSubPath(head, root.Left) || isSubPath(head, root.Right)
}

func match(head *ListNode, root *TreeNode) bool {
	if head == nil {
		return true
	}
	if root == nil {
		return false
	}
	if root.Val != head.Val {
		return false
	}
	// 严格匹配：只能调 match，不能调 isSubPath
	return match(head.Next, root.Left) || match(head.Next, root.Right)
}
