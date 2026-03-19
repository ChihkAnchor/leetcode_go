package main

/**
给你两个单链表的头节点 headA 和 headB ，请你找出并返回两个单链表相交的起始节点。如果两个链表不存在相交节点，返回 null 。

*/

type ListNode struct {
	Val  int
	Next *ListNode
}

func getIntersectionNode(headA, headB *ListNode) *ListNode {
	// 双指针，headA到末尾指向headB， headB到末尾指向headA，两个指针遍历的节点个数相同，如果有相交的链表，双指针到重复节点应该相同
	if headA == nil || headB == nil {
		return nil
	}
	pa, pb := headA, headB
	for pa != pb {
		if pa == nil {
			pa = headB
		} else {
			pa = pa.Next
		}
		if pb == nil {
			pb = headA
		} else {
			pb = pb.Next
		}
	}
	return pa
}

// 超时
func getIntersectionNode1(headA, headB *ListNode) *ListNode {
	var ret *ListNode
	for headB != nil {
		cur := headA
		for cur != nil {
			if headB == cur {
				ret = cur
				return ret
			}
		}
		headB = headB.Next
	}
	return ret
}
