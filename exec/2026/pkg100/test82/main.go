package main

import "fmt"

/**
给定一个已排序的链表的头 head ， 删除原始链表中所有重复数字的节点，只留下不同的数字 。返回 已排序的链表 。
*/

func main() {
	head := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 2,
			Next: &ListNode{
				Val: 3,
				Next: &ListNode{
					Val: 3,
					Next: &ListNode{
						Val: 4,
					},
				},
			},
		},
	}
	result := deleteDuplicates(head)
	for result != nil {
		fmt.Println(result.Val)
		result = result.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteDuplicates(head *ListNode) *ListNode {
	if head == nil {
		return nil
	}
	dummy := &ListNode{}
	dummy.Next = head
	prev := dummy

	for prev.Next != nil {
		// 确认当前节点是否和下一个节点值相同
		cur := prev.Next
		targetVal := cur.Val

		if cur.Next != nil && cur.Next.Val == targetVal {
			//已经重复
			for cur != nil && cur.Val == targetVal {
				cur = cur.Next
			}
			prev.Next = cur
		} else {
			prev = prev.Next
		}
	}
	return dummy.Next
}
