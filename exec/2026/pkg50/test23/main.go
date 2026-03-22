package main

import "fmt"

/**
给你一个链表数组，每个链表都已经按升序排列。
请你将所有链表合并到一个升序链表中，返回合并后的链表。
*/

func main() {
	// [1,4,5],[1,3,4],[2,6]
	l1 := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 4,
			Next: &ListNode{
				Val: 5,
			},
		},
	}
	l2 := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 3,
			Next: &ListNode{
				Val: 4,
			},
		},
	}
	l3 := &ListNode{
		Val: 2,
		Next: &ListNode{
			Val: 6,
		},
	}
	listNodes := make([]*ListNode, 0)
	listNodes = append(listNodes, l1, l2, l3)
	ret := mergeKLists(listNodes)
	for ret != nil {
		fmt.Println(ret.Val)
		ret = ret.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}
	if len(lists) == 1 {
		return lists[0]
	}

	for len(lists) > 1 {
		dummy := &ListNode{}
		cur := dummy
		l1 := lists[0]
		l2 := lists[1]
		lists = lists[2:]
		for l1 != nil && l2 != nil {
			if l1.Val < l2.Val {
				cur.Next = l1
				l1 = l1.Next
				cur = cur.Next
			} else {
				cur.Next = l2
				l2 = l2.Next
				cur = cur.Next
			}
		}
		if l1 != nil {
			cur.Next = l1
		}
		if l2 != nil {
			cur.Next = l2
		}
		lists = append(lists, dummy.Next)
	}
	return lists[0]
}
