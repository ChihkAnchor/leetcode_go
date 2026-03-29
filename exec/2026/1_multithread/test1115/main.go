package main

import (
	"fmt"
	"sync"
)

/**
两个不同的线程将会共用一个 FooBar 实例：

线程 A 将会调用 foo() 方法，而
线程 B 将会调用 bar() 方法
请设计修改程序，以确保 "foobar" 被输出 n 次。

*/

func main() {
	fb := NewFooBar(5)
	fb.wg.Add(2)
	go fb.Bar(func() {
		fmt.Println("bar")
	})
	go fb.Foo(func() {
		fmt.Print("foo")
	})
	fb.fooChan <- 1
	fb.wg.Wait()
	close(fb.fooChan)
	close(fb.barChan)
}

type FooBar struct {
	n       int
	fooChan chan int
	barChan chan int
	wg      sync.WaitGroup
}

func NewFooBar(n int) *FooBar {
	return &FooBar{
		n:       n,
		fooChan: make(chan int, 1),
		barChan: make(chan int, 1),
	}
}

func (fb *FooBar) Foo(printFoo func()) {
	for i := 0; i < fb.n; i++ {
		<-fb.fooChan
		// printFoo() outputs "foo". Do not change or remove this line.
		printFoo()
		fb.barChan <- 1
	}
	fb.wg.Done()
}

func (fb *FooBar) Bar(printBar func()) {
	for i := 0; i < fb.n; i++ {
		<-fb.barChan
		// printBar() outputs "bar". Do not change or remove this line.
		printBar()
		fb.fooChan <- 1
	}
	fb.wg.Done()
}
