// Package clocks 는 시간에 의존하는 코드를 테스트할 수 있도록 시계를 주입 가능하게 한다.
// 운영 코드는 SystemClock 을, 테스트는 시각을 직접 움직이는 FakeClock 을 Clock 으로 넘긴다.
//
//	type Session struct{ clock clocks.Clock }
//
//	s := &Session{clock: clocks.SystemClock()} // 운영
//	f := clocks.NewFakeClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
//	s := &Session{clock: f}                    // 테스트: f.Advance(time.Hour)
//
// clocks 는 common 의 다른 패키지를 import 하지 않는다.
package clocks

import "time"

// Clock 은 현재 시각과 대기를 제공하는 시계이다.
type Clock interface {
	// Now 는 현재 시각을 돌려준다.
	Now() time.Time
	// After 는 d 가 지난 뒤 그때의 시각을 한 번 보내는 채널을 돌려준다. (time.After 와 같은 용도)
	After(d time.Duration) <-chan time.Time
}

// SystemClock 은 time 패키지를 그대로 쓰는 실제 시계를 돌려준다.
func SystemClock() Clock { return systemClock{} }

type systemClock struct{}

func (systemClock) Now() time.Time                         { return time.Now() }
func (systemClock) After(d time.Duration) <-chan time.Time { return time.After(d) }
