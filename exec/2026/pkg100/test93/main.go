package main

import "fmt"

/*
*给你单链表的头指针 head 和两个整数 left 和 right ，其中 left <= right 。请你反转从位置 left 到位置 right 的链表节点，返回 反转后的链表 。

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
	ret := reverseBetween(head, 2, 4)
	for ret != nil {
		fmt.Println(ret.Val)
		ret = ret.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseBetween(head *ListNode, left int, right int) *ListNode {
	// 判断边界条件
	if head == nil || left == right {
		return head
	}
	// 找到left的前一个节点
	dummy := &ListNode{Next: head}
	pre := dummy
	for i := 0; i < left-1; i++ {
		dummy = dummy.Next
	}
	// 指向left的后一个
	cur := dummy.Next

	// 采用头插法，每次把cur的下一个节点放到dummy的后面
	for i := 0; i < right-left; i++ {
		next := cur.Next
		cur.Next = next.Next
		tmp := dummy.Next
		dummy.Next = next
		next.Next = tmp
	}

	return pre.Next
}
