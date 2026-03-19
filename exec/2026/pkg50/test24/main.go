package main

import "fmt"

/**
给你一个链表，两两交换其中相邻的节点，并返回交换后链表的头节点。你必须在不修改节点内部的值的情况下完成本题（即，只能进行节点交换）。
*/

func main() {
	head := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 2,
			Next: &ListNode{
				Val: 3,
				Next: &ListNode{
					Val: 4,
				},
			},
		},
	}
	ret := swapPairs(head)
	for ret != nil {
		fmt.Println(ret.Val)
		ret = ret.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func swapPairs(head *ListNode) *ListNode {
	if head == nil {
		return nil
	}
	dummy := &ListNode{}
	dummy.Next = head
	if dummy.Next.Next == nil {
		return dummy.Next
	}
	nextHead := dummy.Next.Next.Next
	// 交换
	tmpfirt := dummy.Next
	tmpsecond := tmpfirt.Next
	dummy.Next = tmpsecond
	tmpsecond.Next = tmpfirt

	next := swapPairs(nextHead)
	tmpfirt.Next = next
	return dummy.Next
}
