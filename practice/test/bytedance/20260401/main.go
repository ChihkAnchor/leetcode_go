package main

import (
	"fmt"
	"sync"
)

/**
标题
多线程循环打印123

题目描述
启动3个线程，线程1无限循环打印1、线程2无限循环打印2、线程3无限循环打印3，要求按123123…顺序循环打印
*/

func main() {
	h := handler{
		wg:        sync.WaitGroup{},
		chan1:     make(chan int, 1),
		chan2:     make(chan int, 1),
		chan3:     make(chan int, 1),
		closeChan: make(chan int, 1),
		epoch:     3,
	}
	h.wg.Add(3)
	go h.printNums1()
	go h.printNums2()
	go h.printNums3()
	h.chan1 <- 1
	h.wg.Wait()
}

type handler struct {
	wg        sync.WaitGroup
	chan1     chan int
	chan2     chan int
	chan3     chan int
	closeChan chan int
	epoch     int
	nums      int
}

func (h *handler) printNums1() {
	defer h.wg.Done()
	for {
		select {
		case <-h.chan1:
			if h.nums/3 == h.epoch {
				close(h.closeChan)
				return
			}
			fmt.Println(h.nums%3 + 1)
			h.nums = h.nums + 1
			h.chan2 <- h.nums
		case <-h.closeChan:
			return
		}
	}
}

func (h *handler) printNums2() {
	defer h.wg.Done()
	for {
		select {
		case <-h.chan2:
			if h.nums/3 == h.epoch {
				close(h.closeChan)
				return
			}
			fmt.Println(h.nums%3 + 1)
			h.nums = h.nums + 1
			h.chan3 <- h.nums
		case <-h.closeChan:
			return
		}
	}
}

func (h *handler) printNums3() {
	defer h.wg.Done()
	for {
		select {
		case <-h.chan3:
			if h.nums/3 == h.epoch {
				close(h.closeChan)
				return
			}
			fmt.Println(h.nums%3 + 1)
			h.nums = h.nums + 1
			h.chan1 <- h.nums
		case <-h.closeChan:
			return
		}
	}
}
