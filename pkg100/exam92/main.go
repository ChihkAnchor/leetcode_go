package main

import (
	"fmt"
)

/**
给你单链表的头指针 head 和两个整数 left 和 right ，其中 left <= right 。请你反转从位置 left 到位置 right 的链表节点，返回 反转后的链表 。
*/

func main() {
	l1 := new(ListNode)
	l1.Val = 1
	l2 := new(ListNode)
	l2.Val = 2
	l3 := new(ListNode)
	l3.Val = 3
	l4 := new(ListNode)
	l4.Val = 4
	l5 := new(ListNode)
	l5.Val = 5
	l1.Next = l2
	l2.Next = l3
	l3.Next = l4
	l4.Next = l5
	printList(l1)
	kGroup := reverseBetween(l1, 1, 5)
	printList(kGroup)
}

func printList(list *ListNode) {
	for list != nil {
		fmt.Println(list.Val)
		list = list.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseBetween(head *ListNode, left int, right int) *ListNode {
	if left >= right {
		return head
	}
	// 找到翻转的起点和终点
	dummy := &ListNode{}
	dummy.Next = head
	fast := dummy
	slow := dummy
	for i := 0; i < right-left; i++ {
		fast = fast.Next
	}
	lastEnd := slow
	for i := 0; i < left; i++ {
		lastEnd = slow
		slow = slow.Next
		fast = fast.Next
	}
	nextStart := fast.Next
	fast.Next = nil

	// 使用头插法翻转链表
	newDummy := lastEnd
	cur := lastEnd.Next
	lastEnd.Next = nextStart
	for cur != nil {
		hold := newDummy.Next
		newDummy.Next = cur
		cur = cur.Next
		newDummy.Next.Next = hold
	}
	return dummy.Next
}
