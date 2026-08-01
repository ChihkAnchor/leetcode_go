package main

/**
Tk 有一个魔法藤蔓，这个藤蔓有 n 个魔法段，这个魔法藤蔓从头到尾均有一个魔法硬度 {a_1,a_2,……,a_n}，Tk 想要进行一定以下操作（每次二选一），直到开头的那一段被剪掉：
* 选择选择剩余藤蔓中魔法硬度最高的魔法段（如果有多个满足条件的只能选择距离开头最远的一个魔法段），将此魔法段及其后面的魔法段剪掉。
* 选择选择剩余藤蔓中魔法硬度最低的魔法段（如果有多个满足条件的只能选择距离开头最远的一个魔法段），将此魔法段及其后面的魔法段剪掉。
Tk 想知道满足条件最少要操作多少次。
*/

func main() {
	nums := []int{4, 5, 6, 3, 10, 6, 1}
	findMinOps(nums)
}

func findMinOps(nums []int) int {
	n := len(nums)
	preMaxPos := make([]int, n+1)
	preMinPos := make([]int, n+1)

	mx, mn := nums[0], nums[0]
	maxPos, minPos := 1, 1

	for i := 1; i <= n; i++ {
		if nums[i-1] >= mx {
			mx = nums[i-1]
			maxPos = i
		}
		if nums[i-1] <= mn {
			mn = nums[i-1]
			minPos = i
		}
		preMaxPos[i] = maxPos
		preMinPos[i] = minPos
	}

	dp := make([]int, n+1)
	for r := 1; r <= n; r++ {
		a := dp[preMaxPos[r]-1]
		b := dp[preMinPos[r]-1]
		if a < b {
			dp[r] = a + 1
		} else {
			dp[r] = b + 1
		}
	}

	return dp[n]
}
