package main

import "fmt"

/**
将两个升序链表合并为一个新的 升序 链表并返回。新链表是通过拼接给定的两个链表的所有节点组成的。

输入：l1 = [1,2,4], l2 = [1,3,4]
输出：[1,1,2,3,4,4]
*/

func main() {
	list1 := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 2,
			Next: &ListNode{
				Val: 4,
			},
		},
	}
	list2 := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 3,
			Next: &ListNode{
				Val: 4,
			},
		},
	}
	lists := mergeTwoLists(list1, list2)
	for lists != nil {
		fmt.Println(lists.Val)
		lists = lists.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}
	dummy := &ListNode{}
	newlist := dummy
	for list1 != nil && list2 != nil {
		if list1.Val <= list2.Val {
			newlist.Next = list1
			newlist = newlist.Next
			list1 = list1.Next
		} else {
			newlist.Next = list2
			newlist = newlist.Next
			list2 = list2.Next
		}
	}
	if list1 != nil {
		newlist.Next = list1
	}
	if list2 != nil {
		newlist.Next = list2
	}
	return dummy.Next
}
