package main

import "fmt"

/**
给你一个链表，删除链表的倒数第 n 个结点，并且返回链表的头结点。

输入：head = [1,2,3,4,5], n = 2
输出：[1,2,3,5]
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

	h2 := &ListNode{
		Val: 1,
	}

	node := removeNthFromEnd(head, 2)
	for node != nil {
		fmt.Println(node.Val)
		node = node.Next
	}
	fmt.Println("======")
	node = removeNthFromEnd(h2, 1)
	for node != nil {
		fmt.Println(node.Val)
		node = node.Next
	}
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	// 删除倒数n个节点，使用快慢节点，快节点比慢节点多n个身位
	// 当快节点到达末尾时，慢节点正好对应到待删除节点的前一个
	dummy := &ListNode{}
	dummy.Next = head
	fast, slow := dummy, dummy
	for i := 0; i < n; i++ {
		fast = fast.Next
	}
	if fast.Next == nil {
		// fast已经是最后一个了,说明要删除第一个元素
		return dummy.Next.Next
	}
	for fast.Next != nil {
		slow = slow.Next
		fast = fast.Next
	}
	slow.Next = slow.Next.Next
	return head
}
