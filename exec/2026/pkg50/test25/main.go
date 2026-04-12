package main

import "fmt"

/**
给你链表的头节点 head ，每 k 个节点一组进行翻转，请你返回修改后的链表。

k 是一个正整数，它的值小于或等于链表的长度。如果节点总数不是 k 的整数倍，那么请将最后剩余的节点保持原有顺序。

你不能只是单纯的改变节点内部的值，而是需要实际进行节点交换。
*/

func main() {
	list := ListNode{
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
	result := reverseKGroup(&list, 3)
	for result != nil {
		fmt.Println(result.Val)
		result = result.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseKGroup(head *ListNode, k int) *ListNode {
	if k == 1 {
		return head
	}
	curGroupHead := head
	lastGroupTail := &ListNode{}
	lastGroupTail.Next = head
	ret := lastGroupTail
	for {
		cnt := 0
		reverseHead := curGroupHead
		curNode := &ListNode{}
		curNode.Next = curGroupHead
		for cnt != k && curNode != nil {
			cnt++
			curNode = curNode.Next
		}
		if cnt != k || curNode == nil {
			break
		}
		// 保存新的下一组的头
		curGroupHead = curNode.Next
		// 断开最后一个节点与后面的联系
		curNode.Next = nil
		newhead, newtail := reverseKEle(reverseHead)
		newtail.Next = curGroupHead
		lastGroupTail.Next = newhead
		lastGroupTail = newtail
	}
	return ret.Next
}

func reverseKEle(head *ListNode) (newhead, newtail *ListNode) {
	dummy := &ListNode{}
	cur := head
	for cur != nil {
		tmp := cur
		cur = cur.Next
		tmp.Next = dummy.Next
		dummy.Next = tmp
	}
	return dummy.Next, head
}
