package main

/**
给你单链表的头节点 head ，请你反转链表，并返回反转后的链表。
*/

func main() {
	n1 := new(ListNode)
	n1.Val = 1
	n2 := new(ListNode)
	n2.Val = 2
	n3 := new(ListNode)
	n3.Val = 3
	n1.Next = n2
	n2.Next = n3
	list := reverseList(n1)
	for list != nil {
		println(list.Val)
		list = list.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	dummy := &ListNode{}
	// 头插法
	cur := head
	for cur != nil {
		next := cur.Next
		tmp := dummy.Next
		dummy.Next = cur
		cur.Next = tmp
		cur = next
	}
	return dummy.Next
}
