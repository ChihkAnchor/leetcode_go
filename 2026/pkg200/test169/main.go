package main

func main() {

}

func majorityElement(nums []int) int {
	ele2num := make(map[int]int)
	for _, num := range nums {
		if cnt, ok := ele2num[num]; ok {
			ele2num[num] = cnt + 1
		} else {
			ele2num[num] = 1
		}
	}
	retEle, maxcnt := 0, 0
	for ele, cnt := range ele2num {
		if cnt > maxcnt {
			retEle = ele
			maxcnt = cnt
		}
	}
	return retEle
}
