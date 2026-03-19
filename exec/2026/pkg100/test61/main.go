package main

import "fmt"

/**
给你一个链表的头节点 head ，旋转链表，将链表每个节点向右移动 k 个位置。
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
					Next: &ListNode{
						Val: 5,
					},
				},
			},
		},
	}
	right := rotateRight(head, 4)
	for right != nil {
		fmt.Println(right.Val)
		right = right.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func rotateRight(head *ListNode, k int) *ListNode {
	if k == 0 || head == nil {
		return head
	}
	length := 0
	tmp := head
	for tmp != nil {
		length++
		tmp = tmp.Next
	}
	k = k % length
	if k == 0 {
		return head
	}
	slow, fast := head, head
	for i := 0; i < k; i++ {
		fast = fast.Next
	}
	for fast.Next != nil {
		slow = slow.Next
		fast = fast.Next
	}
	newhead := slow.Next
	slow.Next = nil
	fast.Next = head
	return newhead
}
