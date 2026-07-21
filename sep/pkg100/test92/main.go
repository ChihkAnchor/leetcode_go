package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseBetween(head *ListNode, left int, right int) *ListNode {
	// 理解left-1， right+1 的位置
	dummy := &ListNode{}
	dummy.Next = head
	cur := dummy
	idx := 0
	var preleftnode, leftnode, rightnode, postrightnode *ListNode
	for cur != nil {
		if idx == left-1 {
			// left的前一个
			preleftnode = cur
		}
		if idx == left {
			leftnode = cur
		}
		if idx == right+1 {
			postrightnode = cur
			break
		}
		if idx == right {
			rightnode = cur
		}
		idx++
		cur = cur.Next
	}

	rightnode.Next = nil
	newleft, newright := reverse(leftnode)
	preleftnode.Next = newleft
	newright.Next = postrightnode
	return dummy.Next
}

func reverse(node *ListNode) (head, tail *ListNode) {
	dummy := &ListNode{}
	var last *ListNode
	for node != nil {
		tmp := node
		node = node.Next
		tmp.Next = dummy.Next
		if dummy.Next == nil {
			last = tmp
		}
		dummy.Next = tmp
	}
	return dummy.Next, last
}
