package main

import "math/rand"

/**
实现RandomizedSet 类：

RandomizedSet() 初始化 RandomizedSet 对象
bool insert(int val) 当元素 val 不存在时，向集合中插入该项，并返回 true ；否则，返回 false 。
bool remove(int val) 当元素 val 存在时，从集合中移除该项，并返回 true ；否则，返回 false 。
int getRandom() 随机返回现有集合中的一项（测试用例保证调用此方法时集合中至少存在一个元素）。每个元素应该有 相同的概率 被返回。
你必须实现类的所有函数，并满足每个函数的 平均 时间复杂度为 O(1) 。
*/

type RandomizedSet struct {
	randomList []int
	// key -> index
	randomMap map[int]int
}

func Constructor() RandomizedSet {
	return RandomizedSet{
		randomList: make([]int, 0),
		randomMap:  make(map[int]int),
	}
}

func (this *RandomizedSet) Insert(val int) bool {
	// 判断该值是否已经在map中
	if _, ok := this.randomMap[val]; ok {
		return false
	}
	this.randomList = append(this.randomList, val)
	this.randomMap[val] = len(this.randomList) - 1
	return true
}

func (this *RandomizedSet) Remove(val int) bool {
	if _, ok := this.randomMap[val]; !ok {
		return false
	}
	// 把要删除的元素和最后的元素进行交换，更新map后，删除最后的元素
	oldIdx := this.randomMap[val]
	lastIdx := len(this.randomList) - 1
	lastEle := this.randomList[lastIdx]
	this.randomList[oldIdx], this.randomList[lastIdx] = this.randomList[lastIdx], this.randomList[oldIdx]
	this.randomMap[lastEle] = oldIdx
	delete(this.randomMap, val)
	this.randomList = this.randomList[:lastIdx]
	return true
}

func (this *RandomizedSet) GetRandom() int {
	target := rand.Intn(len(this.randomList))
	return this.randomList[target]
}

/**
 * Your RandomizedSet object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Insert(val);
 * param_2 := obj.Remove(val);
 * param_3 := obj.GetRandom();
 */
