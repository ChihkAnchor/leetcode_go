package main

func main() {

}

type Node struct {
	Val      int
	Children []*Node
}

func levelOrder(root *Node) [][]int {
	res := make([][]int, 0)
	if root == nil {
		return nil
	}
	curLevelNode := make([]*Node, 0)
	curLevelNode = append(curLevelNode, root)
	for len(curLevelNode) != 0 {
		nextLevelNode := make([]*Node, 0)
		curVal := make([]int, 0)
		for i := 0; i < len(curLevelNode); i++ {
			tmpNode := curLevelNode[i]
			curVal = append(curVal, tmpNode.Val)
			nextLevelNode = append(nextLevelNode, tmpNode.Children...)
		}
		res = append(res, curVal)
		curLevelNode = nextLevelNode
	}
	return res
}
