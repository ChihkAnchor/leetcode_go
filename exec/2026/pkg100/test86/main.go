package main

/**
给你一个链表的头节点 head 和一个特定值 x ，请你对链表进行分隔，使得所有 小于 x 的节点都出现在 大于或等于 x 的节点之前。

你应当 保留 两个分区中每个节点的初始相对位置。
*/

func main() {

}

type ListNode struct {
	Val  int
	Next *ListNode
}

func partition(head *ListNode, x int) *ListNode {
	dummyLess, dummyGreat := &ListNode{}, &ListNode{}
	curLess, curGreat := dummyLess, dummyGreat
	for head != nil {
		nexhead := head.Next
		head.Next = nil
		if head.Val < x {
			curLess.Next = head
			curLess = curLess.Next
		} else {
			curGreat.Next = head
			curGreat = curGreat.Next
		}
		head = nexhead
	}
	curLess.Next = dummyGreat.Next
	return dummyLess.Next
}
