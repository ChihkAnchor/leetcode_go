package main

/**
给你二叉树的根节点 root ，返回其节点值的 锯齿形层序遍历 。（即先从左往右，再从右往左进行下一层遍历，以此类推，层与层之间交替进行）。
*/

func main() {

}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func zigzagLevelOrder(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}
	ret := make([][]int, 0)
	levelNodes := make([]*TreeNode, 0)
	levelNodes = append(levelNodes, root)
	dirFlag := -1
	for len(levelNodes) > 0 {
		dirFlag = (dirFlag + 1) % 2
		nextLevel := make([]*TreeNode, 0)
		curLevelVal := make([]int, 0)
		for i := 0; i < len(levelNodes); i++ {
			curLevelVal = append(curLevelVal, levelNodes[i].Val)
			if levelNodes[i].Left != nil {
				nextLevel = append(nextLevel, levelNodes[i].Left)
			}
			if levelNodes[i].Right != nil {
				nextLevel = append(nextLevel, levelNodes[i].Right)
			}
		}
		if dirFlag == 1 {
			// 翻转
			tmp := make([]int, 0)
			for i := len(curLevelVal) - 1; i >= 0; i-- {
				tmp = append(tmp, curLevelVal[i])
			}
			curLevelVal = tmp
		}
		ret = append(ret, curLevelVal)
		levelNodes = nextLevel
	}
	return ret
}
