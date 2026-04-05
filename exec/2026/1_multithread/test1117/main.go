package main

import (
	"fmt"
	"sync"
)

/**
现在有两种线程，氧 oxygen 和氢 hydrogen，你的目标是组织这两种线程来产生水分子。

存在一个屏障（barrier）使得每个线程必须等候直到一个完整水分子能够被产生出来。

氢和氧线程会被分别给予 releaseHydrogen 和 releaseOxygen 方法来允许它们突破屏障。

这些线程应该三三成组突破屏障并能立即组合产生一个水分子。

你必须保证产生一个水分子所需线程的结合必须发生在下一个水分子产生之前。

换句话说:

如果一个氧线程到达屏障时没有氢线程到达，它必须等候直到两个氢线程到达。
如果一个氢线程到达屏障时没有其它线程到达，它必须等候直到一个氧线程和另一个氢线程到达。
书写满足这些限制条件的氢、氧线程同步代码。
*/

// H2O 结构体定义
type H2O struct {
	// 信号量（使用带缓冲的 Channel 实现）
	chHydrogen chan struct{} // 允许 2 个氢通过
	chOxygen   chan struct{} // 允许 1 个氧通过
	chBarrier  chan struct{} // 屏障，用于同步一轮结束

	// 用于保护计数器的互斥锁
	mu sync.Mutex
	// 记录当前这一轮已经通过屏障的线程数
	count int
}

// NewH2O 初始化
func NewH2O() *H2O {
	h := &H2O{
		chHydrogen: make(chan struct{}, 2), // 初始放 2 个令牌
		chOxygen:   make(chan struct{}, 1), // 初始放 1 个令牌
		chBarrier:  make(chan struct{}, 3), // 屏障容量为 3，用于收集 3 个线程的完成信号
		count:      0,
	}
	// 初始化令牌
	h.chHydrogen <- struct{}{}
	h.chHydrogen <- struct{}{}
	h.chOxygen <- struct{}{}
	return h
}

// Hydrogen 氢线程逻辑
func (h *H2O) Hydrogen(releaseHydrogen func()) {
	// 1. 获取氢令牌（如果没有令牌，则阻塞等待）
	<-h.chHydrogen

	// 2. 释放氢（输出 "H"）
	releaseHydrogen()

	// 3. 尝试突破屏障
	h.checkBarrier()
}

// Oxygen 氧线程逻辑
func (h *H2O) Oxygen(releaseOxygen func()) {
	// 1. 获取氧令牌
	<-h.chOxygen

	// 2. 释放氧（输出 "O"）
	releaseOxygen()

	// 3. 尝试突破屏障
	h.checkBarrier()
}

// checkBarrier 内部辅助方法：处理同步和重置逻辑
func (h *H2O) checkBarrier() {
	h.mu.Lock()
	h.count++
	// 如果是第 3 个到达的线程（也就是这一组的最后一个）
	if h.count == 3 {
		h.count = 0 // 重置计数器，为下一轮做准备

		// 重新发放下一轮的令牌
		h.chHydrogen <- struct{}{}
		h.chHydrogen <- struct{}{}
		h.chOxygen <- struct{}{}

		// 唤醒所有等待的线程（虽然逻辑上大家都在等令牌，但这里是为了确保流程完整性）
		// 在这个特定实现中，其实只要重置令牌，下一轮的前两个线程就会自动跑起来。
		// 但为了符合题目“屏障”的概念，我们可以认为这里完成了这一轮。
	}
	h.mu.Unlock()
}

// --- 测试代码 ---

func main() {
	h2o := NewH2O()
	var wg sync.WaitGroup

	// 模拟生成 2 个水分子，即 4个H, 2个O
	// 故意打乱启动顺序，测试同步能力
	threads := []string{"H", "O", "H", "H", "O", "H"}

	for _, t := range threads {
		wg.Add(1)
		go func(threadType string) {
			defer wg.Done()
			if threadType == "H" {
				h2o.Hydrogen(func() { fmt.Print("H") })
			} else {
				h2o.Oxygen(func() { fmt.Print("O") })
			}
		}(t)
	}

	wg.Wait()
	fmt.Println() // 换行
}
