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
	timers  []*fakeTimer // AfterFunc 의 대기 중인 예약 (등록 순)
	seq     uint64       // 마지막으로 등록한 예약의 번호
}

type fakeClockWaiter struct {
	deadline time.Time
	ch       chan time.Time
}

var _ Clock = (*FakeClock)(nil)

type fakeTimer struct {
	clock     *FakeClock
	deadline  time.Time
	f         func()
	seq       uint64
	immediate bool // d <= 0 으로 등록
}

// Stop 은 예약을 취소한다.
func (t *fakeTimer) Stop() bool {
	c := t.clock
	c.mu.Lock()
	defer c.mu.Unlock()
	i := slices.Index(c.timers, t)
	if i < 0 {
		return false
	}
	c.timers = slices.Delete(c.timers, i, i+1)
	return true
}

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

// AfterFunc 는 시각이 d 이상 앞으로 옮겨지면 f 를 호출하도록 예약한다.
// f 는 마감을 넘긴 Set, Advance 를 호출한 고루틴에서, 그 호출이 돌아오기 전에 실행된다.
// d 가 0 이하여도 AfterFunc 안에서는 실행하지 않고 다음 Set, Advance (Advance(0) 포함) 때 실행한다.
func (f *FakeClock) AfterFunc(d time.Duration, fn func()) Timer {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seq++
	t := &fakeTimer{clock: f, deadline: f.now.Add(max(d, 0)), f: fn, seq: f.seq, immediate: d <= 0}
	f.timers = append(f.timers, t)
	return t
}

// Set 은 현재 시각을 t 로 바꾸고, 마감이 된 AfterFunc 를 실행하고 After 채널에 시각을 보낸다.
//
// AfterFunc 는 마감이 이른 것부터(같으면 등록 순) 하나씩 실행하며, 실행하는 동안 현재 시각은 그 마감 시각이다.
// 따라서 f 안에서 다시 예약한 것도 마감이 t 이내이면 같은 호출에서 실행된다. (d 가 0 이하인 재예약은 다음 호출로 미룬다)
// f 는 잠금을 푼 상태에서 실행하므로 FakeClock 의 메서드를 호출할 수 있다.
//
// 과거로 옮기면 대기 중인 After, AfterFunc 는 원래의 마감 시각까지 계속 기다린다.
func (f *FakeClock) Set(t time.Time) {
	f.mu.Lock()
	last := f.seq // 이 호출을 시작하기 전에 등록된 예약의 마지막 번호
	for {
		timer := f.popDue(t, last)
		if timer == nil {
			break
		}
		if timer.deadline.After(f.now) {
			f.now = timer.deadline
		}
		f.mu.Unlock()
		timer.f()
		f.mu.Lock()
	}
	defer f.mu.Unlock()
	f.now = t
	f.waiters = slices.DeleteFunc(f.waiters, func(w fakeClockWaiter) bool {
		if w.deadline.After(t) {
			return false
		}
		w.ch <- t // 버퍼 1 이고 한 번만 보내므로 막히지 않는다
		return true
	})
}

// Advance 는 현재 시각을 d 만큼 옮긴다. 마감 처리는 Set 과 같다.
func (f *FakeClock) Advance(d time.Duration) {
	f.Set(f.Now().Add(d))
}

// Waiters 는 아직 마감이 되지 않은 After 와 AfterFunc 의 수를 돌려준다. Stop 한 예약은 세지 않는다.
// 다른 고루틴이 대기에 들어간 것을 확인한 뒤 Advance 할 때 쓴다.
func (f *FakeClock) Waiters() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.waiters) + len(f.timers)
}

// popDue 는 t 까지 마감인 예약 중 가장 이른 것을 꺼낸다. f.mu 를 잡은 상태에서 호출한다.
func (f *FakeClock) popDue(t time.Time, last uint64) *fakeTimer {
	best := -1
	for i, timer := range f.timers {
		if timer.deadline.After(t) || (timer.immediate && timer.seq > last) {
			continue
		}
		if best < 0 || timer.deadline.Before(f.timers[best].deadline) {
			best = i
		}
	}
	if best < 0 {
		return nil
	}
	timer := f.timers[best]
	f.timers = slices.Delete(f.timers, best, best+1)
	return timer
}
