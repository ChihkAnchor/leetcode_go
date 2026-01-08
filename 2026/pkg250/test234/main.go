package main

/**
给你一个单链表的头节点 head ，请你判断该链表是否为回文链表。如果是，返回 true ；否则，返回 false 。

*/

type ListNode struct {
	Val  int
	Next *ListNode
}

func isPalindrome(head *ListNode) bool {
	nums := make([]int, 0)
	for head != nil {
		nums = append(nums, head.Val)
		head = head.Next
	}

	left, right := 0, len(nums)-1
	for left <= right {
		if nums[left] != nums[right] {
			return false
		}
		left++
		right--
	}
	return true
}
