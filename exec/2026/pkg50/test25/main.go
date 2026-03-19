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
	if k < 2 {
		return head
	}

	// 定义一个前置节点
	pre := &ListNode{}
	pre.Next = head
	flag := true
	ret := &ListNode{}
	for true {

		// 找k个元素，然后翻转，返回翻转后的末尾
		newPre, reversed := resversek(pre, k)
		if !reversed {
			// 说明最后一组不够k个了
			break
		}
		if flag {
			ret = pre.Next
			flag = false
		}
		// 继续翻转下一组
		pre = newPre
	}
	return ret
}

func resversek(pre *ListNode, k int) (*ListNode, bool) {
	// 先检查到末尾够不够k个，如果不够直接返回
	cur := pre
	for i := 0; i < k; i++ {
		if cur.Next == nil {
			return pre, false
		}
		cur = cur.Next
	}
	last := cur
	// cur恢复到第一个
	cur = pre.Next
	pre.Next = last.Next
	last.Next = nil

	// 开始翻转，在pre后面放k个节点，两个链
	for i := 0; i < k; i++ {
		preNext := pre.Next
		pre.Next = cur
		// cur往后挪一个
		cur = cur.Next
		pre.Next.Next = preNext
	}
	cur = pre
	for i := 0; i < k; i++ {
		cur = cur.Next
	}
	return cur, true
}
