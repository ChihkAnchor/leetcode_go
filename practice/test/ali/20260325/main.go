package main

/**
滑动窗口限流
*/

import (
	"sync"
	"time"
)

type limiter struct {
	mu       sync.Mutex
	reqSeq   []int64
	windowUs int64 // 窗口长度，微秒
	parallel int
}

func NewLimiter(windowSec int64, parallel int) *limiter {
	return &limiter{
		windowUs: windowSec * 1e6,
		parallel: parallel,
	}
}

func (l *limiter) canHandle(req interface{}) bool {
	nowUs := time.Now().UnixMicro()
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.push(nowUs)
}

func (l *limiter) push(nowUs int64) bool {
	l.popExpire(nowUs)
	if len(l.reqSeq) < l.parallel {
		l.reqSeq = append(l.reqSeq, nowUs)
		return true
	}
	return false
}

func (l *limiter) popExpire(nowUs int64) {
	threshold := nowUs - l.windowUs
	firstValid := 0
	for firstValid < len(l.reqSeq) && l.reqSeq[firstValid] < threshold {
		firstValid++
	}
	l.reqSeq = l.reqSeq[firstValid:]
}
