package clocks

import (
	"slices"
	"sync"
	"time"
)

// FakeClock 은 Set, Advance 로만 시각이 움직이는 테스트용 시계이다. 여러 고루틴에서 함께 써도 안전하다.
type FakeClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []fakeClockWaiter
}

type fakeClockWaiter struct {
	deadline time.Time
	ch       chan time.Time
}

var _ Clock = (*FakeClock)(nil)

// NewFakeClock 은 현재 시각이 t 인 FakeClock 을 만든다.
func NewFakeClock(t time.Time) *FakeClock {
	return &FakeClock{now: t}
}

// Now 는 FakeClock 의 현재 시각을 돌려준다.
func (f *FakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// After 는 시각이 d 이상 앞으로 옮겨지면 그때의 시각을 보내는 채널(버퍼 1)을 돌려준다.
// d 가 0 이하이면 바로 현재 시각을 보낸다. 받는 쪽이 없어도 Set, Advance 는 막히지 않는다.
func (f *FakeClock) After(d time.Duration) <-chan time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	ch := make(chan time.Time, 1)
	if d <= 0 {
		ch <- f.now
		return ch
	}
	f.waiters = append(f.waiters, fakeClockWaiter{deadline: f.now.Add(d), ch: ch})
	return ch
}

// Set 은 현재 시각을 t 로 바꾸고, 마감이 된 After 채널에 시각을 보낸다.
// 과거로 옮기면 대기 중인 After 는 원래의 마감 시각까지 계속 기다린다.
func (f *FakeClock) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.set(t)
}

// Advance 는 현재 시각을 d 만큼 옮긴다. 마감 처리는 Set 과 같다.
func (f *FakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.set(f.now.Add(d))
}

// Waiters 는 아직 마감이 되지 않은 After 의 수를 돌려준다.
// 다른 고루틴이 After 를 호출해 대기에 들어간 것을 확인한 뒤 Advance 할 때 쓴다.
func (f *FakeClock) Waiters() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.waiters)
}

// set 은 f.mu 를 잡은 상태에서 호출한다.
func (f *FakeClock) set(t time.Time) {
	f.now = t
	f.waiters = slices.DeleteFunc(f.waiters, func(w fakeClockWaiter) bool {
		if w.deadline.After(t) {
			return false
		}
		w.ch <- t // 버퍼 1 이고 한 번만 보내므로 막히지 않는다
		return true
	})
}
