package main

import "fmt"

/**
给定一个非空二叉树的根节点 root , 以数组的形式返回每一层节点的平均值。与实际答案相差 10-5 以内的答案可以被接受。
*/

func main() {
	n1 := new(TreeNode)
	n1.Val = 3
	n2 := new(TreeNode)
	n2.Val = 9
	n3 := new(TreeNode)
	n3.Val = 20
	n4 := new(TreeNode)
	n4.Val = 15
	n5 := new(TreeNode)
	n5.Val = 7
	n1.Left = n2
	n1.Right = n3
	n3.Left = n4
	n3.Right = n5
	ret := averageOfLevels(n1)
	fmt.Println(ret)
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func averageOfLevels(root *TreeNode) []float64 {
	if root == nil {
		return nil
	}

	allRet := make([][]int, 0)
	levelNode := make([]*TreeNode, 0)

	levelNode = append(levelNode, root)

	for len(levelNode) != 0 {
		// 创建每一层的节点
		nextLevel := make([]*TreeNode, 0)
		levelVal := make([]int, 0)
		for i := 0; i < len(levelNode); i++ {
			curNode := levelNode[i]
			levelVal = append(levelVal, curNode.Val)
			if curNode.Left != nil {
				nextLevel = append(nextLevel, curNode.Left)
			}
			if curNode.Right != nil {
				nextLevel = append(nextLevel, curNode.Right)
			}
			if i == len(levelNode)-1 {
				levelNode = nextLevel
				allRet = append(allRet, levelVal)
				break
			}
		}
	}

	ret := make([]float64, 0)
	for i := 0; i < len(allRet); i++ {
		ret = append(ret, avg(allRet[i]))
	}
	return ret
}

func avg(a []int) float64 {
	sum := 0
	for i := 0; i < len(a); i++ {
		sum += a[i]
	}
	return float64(sum) / float64(len(a))
}
