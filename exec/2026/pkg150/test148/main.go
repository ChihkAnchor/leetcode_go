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
	tail := head
	for tail.Next != nil {
		tail = tail.Next
	}
	ret := sortHalf(head, tail)
	return ret
}

func sortHalf(left, right *ListNode) *ListNode {
	if left == right {
		return left
	}
	// 找到中点
	slow, fast := left, left
	for fast != right && fast.Next != right {
		slow = slow.Next
		fast = fast.Next.Next
	}
	mid := slow
	newleft := mid.Next
	mid.Next = nil
	sortedLeft := sortHalf(left, mid)
	sortedRight := sortHalf(newleft, right)
	sortedList := mergeSortedList(sortedLeft, sortedRight)
	return sortedList
}

func mergeSortedList(left, right *ListNode) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for left != nil && right != nil {
		if left.Val < right.Val {
			cur.Next = left
			cur = cur.Next
			left = left.Next
		} else {
			cur.Next = right
			cur = cur.Next
			right = right.Next
		}
	}
	if left != nil {
		cur.Next = left
	}
	if right != nil {
		cur.Next = right
	}
	return dummy.Next
}
