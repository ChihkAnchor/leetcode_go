package main

import (
	"fmt"
	"sync"
)

/**
编写一个可以从 1 到 n 输出代表这个数字的字符串的程序，但是：

如果这个数字可以被 3 整除，输出 "fizz"。
如果这个数字可以被 5 整除，输出 "buzz"。
如果这个数字可以同时被 3 和 5 整除，输出 "fizzbuzz"。
例如，当 n = 15，输出： 1, 2, fizz, 4, buzz, fizz, 7, 8, fizz, buzz, 11, fizz, 13, 14, fizzbuzz。

假设有这么一个类：

class FizzBuzz {
  public FizzBuzz(int n) { ... }               // constructor
  public void fizz(printFizz) { ... }          // only output "fizz"
  public void buzz(printBuzz) { ... }          // only output "buzz"
  public void fizzbuzz(printFizzBuzz) { ... }  // only output "fizzbuzz"
  public void number(printNumber) { ... }      // only output the numbers
}
请你实现一个有四个线程的多线程版  FizzBuzz， 同一个 FizzBuzz 实例会被如下四个线程使用：

线程A将调用 fizz() 来判断是否能被 3 整除，如果可以，则输出 fizz。
线程B将调用 buzz() 来判断是否能被 5 整除，如果可以，则输出 buzz。
线程C将调用 fizzbuzz() 来判断是否同时能被 3 和 5 整除，如果可以，则输出 fizzbuzz。
线程D将调用 number() 来实现输出既不能被 3 整除也不能被 5 整除的数字。
*/

func main() {
	fb := &FizzBuzz{
		fizzChan:     make(chan int, 1),
		buzzChan:     make(chan int, 1),
		fizzbuzzChan: make(chan int, 1),
		numChan:      make(chan int, 1),
		closeChan:    make(chan int, 1),
		n:            30,
	}
	fb.wg.Add(4)
	go fb.fizz()
	go fb.buzz()
	go fb.fizzbuzz()
	go fb.number()
	fb.numChan <- 1
	fb.wg.Wait()
	fmt.Println()
	fmt.Println("done")
}

type FizzBuzz struct {
	wg           sync.WaitGroup
	fizzChan     chan int
	buzzChan     chan int
	fizzbuzzChan chan int
	numChan      chan int
	closeChan    chan int
	n            int
}

func (f *FizzBuzz) fizz() {
	defer f.wg.Done()
	for {
		select {
		case num := <-f.fizzChan:
			if num > f.n {
				close(f.closeChan)
				return
			}
			fmt.Println("fizz")
			num = num + 1
			if num%3 == 0 && num%5 == 0 {
				f.fizzbuzzChan <- num
			} else if num%3 == 0 {
				f.fizzChan <- num
			} else if num%5 == 0 {
				f.buzzChan <- num
			} else {
				f.numChan <- num
			}
		case <-f.closeChan:
			return
		}
	}
}

func (f *FizzBuzz) buzz() {
	defer f.wg.Done()
	for {
		select {
		case num := <-f.buzzChan:
			if num > f.n {
				close(f.closeChan)
				return
			}
			fmt.Println("buzz")
			num = num + 1
			if num%3 == 0 && num%5 == 0 {
				f.fizzbuzzChan <- num
			} else if num%3 == 0 {
				f.fizzChan <- num
			} else if num%5 == 0 {
				f.buzzChan <- num
			} else {
				f.numChan <- num
			}
		case <-f.closeChan:
			return
		}
	}
}

func (f *FizzBuzz) fizzbuzz() {
	defer f.wg.Done()
	for {
		select {
		case num := <-f.fizzbuzzChan:
			if num > f.n {
				close(f.closeChan)
				return
			}
			fmt.Println("fizzbuzz")
			num = num + 1
			if num%3 == 0 && num%5 == 0 {
				f.fizzbuzzChan <- num
			} else if num%3 == 0 {
				f.fizzChan <- num
			} else if num%5 == 0 {
				f.buzzChan <- num
			} else {
				f.numChan <- num
			}
		case <-f.closeChan:
			return
		}
	}
}
func (f *FizzBuzz) number() {
	defer f.wg.Done()
	for {
		select {
		case num := <-f.numChan:
			if num > f.n {
				close(f.closeChan)
				return
			}
			fmt.Println(num)
			num = num + 1
			if num%3 == 0 && num%5 == 0 {
				f.fizzbuzzChan <- num
			} else if num%3 == 0 {
				f.fizzChan <- num
			} else if num%5 == 0 {
				f.buzzChan <- num
			} else {
				f.numChan <- num
			}
		case <-f.closeChan:
			return
		}
	}
}
