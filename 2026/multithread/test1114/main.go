package main

import (
	"fmt"
	"time"
)

/**
给你一个类：

public class Foo {
  public void first() { print("first"); }
  public void second() { print("second"); }
  public void third() { print("third"); }
}
三个不同的线程 A、B、C 将会共用一个 Foo 实例。

线程 A 将会调用 first() 方法
线程 B 将会调用 second() 方法
线程 C 将会调用 third() 方法
请设计修改程序，以确保 second() 方法在 first() 方法之后被执行，third() 方法在 second() 方法之后被执行。

*/

func main() {
	c1 := make(chan int, 1)
	c2 := make(chan int, 1)
	c3 := make(chan int, 1)
	f := &Foo{
		chan1: c1,
		chan2: c2,
		chan3: c3,
	}
	f.chan1 <- 1
	go func() {
		for {
			f.First()
		}
	}()
	go func() {
		for {
			f.Second()
		}
	}()
	go func() {
		for {
			f.Third()
		}
	}()
	time.Sleep(10 * time.Second)
}

type Foo struct {
	chan1 chan int
	chan2 chan int
	chan3 chan int
}

func NewFoo() *Foo {
	return &Foo{}
}

func (f *Foo) First() {
	<-f.chan1
	// Do not change this line
	fmt.Println("1")
	f.chan2 <- 1
}

func (f *Foo) Second() {
	// / Do not change this line
	<-f.chan2
	fmt.Println("2")
	f.chan3 <- 1
}

func (f *Foo) Third() {
	// Do not change this line
	<-f.chan3
	fmt.Println("3")
	f.chan1 <- 1
}
