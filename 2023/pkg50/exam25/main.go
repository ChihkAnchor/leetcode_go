package main

import "fmt"

/**
给你链表的头节点 head ，每 k 个节点一组进行翻转，请你返回修改后的链表。
k 是一个正整数，它的值小于或等于链表的长度。如果节点总数不是 k 的整数倍，那么请将最后剩余的节点保持原有顺序。
你不能只是单纯的改变节点内部的值，而是需要实际进行节点交换。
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
	kGroup := reverseKGroup(l1, 3)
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

func reverseKGroup(head *ListNode, k int) *ListNode {
	if head == nil {
		return nil
	}

	dummy := &ListNode{}
	dummy.Next = head
	cur := dummy
	group := k
	// 找到该组的结尾，下一组的开始，使用头插法翻转
	for group > 0 && cur.Next != nil {
		cur = cur.Next
		group--
	}
	if group > 0 {
		return head
	}
	nextgrouphead := cur.Next
	curgrouptail := cur
	curgrouptail.Next = nil

	// 翻转后续组
	afterHead := reverseKGroup(nextgrouphead, k)

	// 头插法翻转当前组
	newDummy := &ListNode{
		Next: afterHead,
	}
	reverseCur := newDummy
	inGroup := dummy.Next
	for inGroup != nil {
		hold := reverseCur.Next
		reverseCur.Next = inGroup
		inGroup = inGroup.Next
		reverseCur.Next.Next = hold
	}

	return newDummy.Next
}
