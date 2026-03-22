package main

import "fmt"

/**
给你链表的头结点 head ，请将其按 升序 排列并返回 排序后的链表 。
*/

func main() {
	// head := &ListNode{
	// 	Val: 4,
	// 	Next: &ListNode{
	// 		Val: 2,
	// 		Next: &ListNode{
	// 			Val: 1,
	// 			Next: &ListNode{
	// 				Val: 3,
	// 			},
	// 		},
	// 	},
	// }
	var head *ListNode
	ret := sortList(head)
	for ret != nil {
		fmt.Println(ret.Val)
		ret = ret.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func sortList(head *ListNode) *ListNode {
	if head == nil {
		return nil
	}
	// 二分先将列表拆分为两端有序链表，然后进行合并
	if head != nil && head.Next == nil {
		return head
	}
	// 找出中点
	dummy := &ListNode{Next: head}
	fast, slow := dummy, dummy
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	mid := slow
	postHead := mid.Next
	mid.Next = nil
	presortHead := sortList(head)
	postsortHead := sortList(postHead)
	merged := mergeSortedList(presortHead, postsortHead)
	return merged
}

func mergeSortedList(h1, h2 *ListNode) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for h1 != nil && h2 != nil {
		if h1.Val > h2.Val {
			cur.Next = h2
			h2 = h2.Next
			cur = cur.Next
		} else {
			cur.Next = h1
			h1 = h1.Next
			cur = cur.Next
		}
	}
	if h1 != nil {
		cur.Next = h1
	}
	if h2 != nil {
		cur.Next = h2
	}
	return dummy.Next
}
