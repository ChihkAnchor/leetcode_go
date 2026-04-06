package main

/**
给定一个二叉树：

struct Node {
  int val;
  Node *left;
  Node *right;
  Node *next;
}
填充它的每个 next 指针，让这个指针指向其下一个右侧节点。如果找不到下一个右侧节点，则将 next 指针设置为 NULL 。

初始状态下，所有 next 指针都被设置为 NULL 。
*/

type Node struct {
	Val   int
	Left  *Node
	Right *Node
	Next  *Node
}

func connect(root *Node) *Node {
	if root == nil {
		return nil
	}
	level := make([]*Node, 0)
	level = append(level, root)

	for len(level) != 0 {
		nextLevel := make([]*Node, 0)
		for i := 0; i < len(level); i++ {
			curNode := level[i]
			if curNode.Left != nil {
				nextLevel = append(nextLevel, curNode.Left)
			}
			if curNode.Right != nil {
				nextLevel = append(nextLevel, curNode.Right)
			}
			if i+1 < len(level) {
				curNode.Next = level[i+1]
			}
		}
		level = nextLevel
	}
	return root
}
