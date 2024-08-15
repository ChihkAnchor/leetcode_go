package main

import "fmt"

/*
*
给你一个链表，删除链表的倒数第 n 个结点，并且返回链表的头结点。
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
	ret := removeNthFromEnd(l1, 1)
	printList(ret)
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

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := new(ListNode)
	dummy.Next = head
	fast := dummy
	slow := dummy
	for i := 0; i < n; i++ {
		fast = fast.Next
	}
	for fast.Next != nil {
		fast = fast.Next
		slow = slow.Next
	}
	slow.Next = slow.Next.Next
	return dummy.Next
}
