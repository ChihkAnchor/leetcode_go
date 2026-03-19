package main

import "fmt"

/**
在一条环路上有 n 个加油站，其中第 i 个加油站有汽油 gas[i] 升。

你有一辆油箱容量无限的的汽车，从第 i 个加油站开往第 i+1 个加油站需要消耗汽油 cost[i] 升。你从其中的一个加油站出发，开始时油箱为空。

给定两个整数数组 gas 和 cost ，如果你可以按顺序绕环路行驶一周，则返回出发时加油站的编号，否则返回 -1 。如果存在解，则 保证 它是 唯一 的。
*/

func main() {
	gas := []int{1, 2, 3, 4, 5}
	cost := []int{3, 4, 5, 1, 2}
	// gas := []int{2, 3, 4}
	// cost := []int{3, 4, 3}
	circuit := canCompleteCircuit(gas, cost)
	fmt.Println(circuit)
}

func canCompleteCircuit(gas []int, cost []int) int {
	for start := 0; start < len(gas); {
		totalGas := 0
		count := 0
		// 尝试走一圈，判断能否走到
		for i := 0; i < len(gas); i++ {
			pos := (start + i) % len(gas)
			// 判断pos位置到下一个位置是否可达
			totalGas += gas[pos] - cost[pos]
			if totalGas < 0 {
				break
			}
			count++
		}
		if count == len(gas) {
			// 说明已经走了一圈了
			return start
		} else {
			start = start + count + 1
		}
	}
	return -1
}
