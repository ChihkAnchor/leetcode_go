package main

import "fmt"

/**
你这个学期必须选修 numCourses 门课程，记为 0 到 numCourses - 1 。

在选修某些课程之前需要一些先修课程。 先修课程按数组 prerequisites 给出，其中 prerequisites[i] = [ai, bi] ，表示如果要学习课程 ai 则 必须 先学习课程  bi 。

例如，先修课程对 [0, 1] 表示：想要学习课程 0 ，你需要先完成课程 1 。
请你判断是否可能完成所有课程的学习？如果可以，返回 true ；否则，返回 false 。

输入：numCourses = 2, prerequisites = [[1,0],[0,1]]
输出：false
解释：总共有 2 门课程。学习课程 1 之前，你需要先完成 课程 0 ；并且学习课程 0 之前，你还应先完成课程 1 。这是不可能的。

*/

func main() {
	prerequisites := [][]int{
		{1, 4},
		{2, 4},
		{3, 1},
		{3, 2},
	}
	finish := canFinish(5, prerequisites)
	fmt.Println(finish)
}

func canFinish(numCourses int, prerequisites [][]int) bool {
	// 构造依赖图，然后构造入度数组
	dependencyMap := make([][]int, numCourses)
	for i := 0; i < numCourses; i++ {
		dependencyMap[i] = make([]int, 0)
	}
	inflow := make([]int, numCourses)
	// 根据先决条件填充上述数组
	for _, prerequire := range prerequisites {
		// A 依赖B，先修B再修A
		courseA, courseB := prerequire[0], prerequire[1]
		dependencyMap[courseB] = append(dependencyMap[courseB], courseA)
		inflow[courseA] = inflow[courseA] + 1
	}

	// queue维护入度为0 的课程
	queue := make([]int, 0)
	for i, pre := range inflow {
		if pre == 0 {
			queue = append(queue, i)
		}
	}

	// 从入度为0 的课程遍历，直到遍历完毕
	nums := 0
	for len(queue) > 0 {
		cur := queue[0]
		nums++
		queue = queue[1:]
		nextCourses := dependencyMap[cur]
		for _, next := range nextCourses {
			inflow[next] = inflow[next] - 1
			if inflow[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return nums == numCourses
}
