package main

/**
给你一个整数数组 nums ，除某个元素仅出现 一次 外，其余每个元素都恰出现 三次 。请你找出并返回那个只出现了一次的元素。

*/

func main() {

}

func singleNumber(nums []int) int {
	// 依次统计每个数的第i位有多少个1，然后对数量进行取余3，剩余0或1个 1 ，剩余的这个值就是目标值的第i位的值
	ans := int32(0)
	for i := 0; i < 32; i++ {
		cnt := int32(0)
		for _, num := range nums {
			cnt += (int32(num) >> i) & 1
		}
		if cnt%3 > 0 {
			ans = ans | 1<<i
		}
	}

	return int(ans)
}
