package clocks_test

import (
	"sync"
	"testing"
	"time"

	"github.com/gtcheols/rcnd-common/clocks"
)

var testStart = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// testReceive 는 채널에 값이 와 있으면 돌려준다. 기다리지 않는다.
func testReceive(ch <-chan time.Time) (time.Time, bool) {
	select {
	case v := <-ch:
		return v, true
	default:
		return time.Time{}, false
	}
}

func TestSystemClock(t *testing.T) {
	c := clocks.SystemClock()
	before := time.Now()
	if now := c.Now(); now.Before(before) {
		t.Fatalf("Now() = %v, before %v", now, before)
	}
	select {
	case <-c.After(time.Millisecond):
	case <-time.After(time.Second):
		t.Fatal("After did not fire")
	}
}

func TestFakeClock_SetAndAdvance(t *testing.T) {
	f := clocks.NewFakeClock(testStart)
	if got := f.Now(); !got.Equal(testStart) {
		t.Fatalf("Now() = %v", got)
	}
	f.Advance(time.Hour)
	if got := f.Now(); !got.Equal(testStart.Add(time.Hour)) {
		t.Fatalf("after Advance: %v", got)
	}
	f.Set(testStart)
	if got := f.Now(); !got.Equal(testStart) {
		t.Fatalf("after Set: %v", got)
	}
}

func TestFakeClock_After(t *testing.T) {
	tests := []struct {
		name string
		d    time.Duration
		move func(f *clocks.FakeClock)
		fire bool
	}{
		{"zero fires at once", 0, func(*clocks.FakeClock) {}, true},
		{"negative fires at once", -time.Second, func(*clocks.FakeClock) {}, true},
		{"not moved", time.Second, func(*clocks.FakeClock) {}, false},
		{"advance short", time.Second, func(f *clocks.FakeClock) { f.Advance(999 * time.Millisecond) }, false},
		{"advance exact", time.Second, func(f *clocks.FakeClock) { f.Advance(time.Second) }, true},
		{"advance in steps", time.Second, func(f *clocks.FakeClock) { f.Advance(time.Second / 2); f.Advance(time.Second / 2) }, true},
		{"set forward", time.Second, func(f *clocks.FakeClock) { f.Set(testStart.Add(time.Minute)) }, true},
		{"set backward keeps deadline", time.Second, func(f *clocks.FakeClock) {
			f.Set(testStart.Add(-time.Hour))
			f.Advance(time.Hour)
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := clocks.NewFakeClock(testStart)
			ch := f.After(tt.d)
			tt.move(f)
			v, ok := testReceive(ch)
			if ok != tt.fire {
				t.Fatalf("fired = %v, want %v", ok, tt.fire)
			}
			if ok && !v.Equal(f.Now()) {
				t.Fatalf("value = %v, want %v", v, f.Now())
			}
			wantWaiters := 1
			if tt.fire {
				wantWaiters = 0
			}
			if got := f.Waiters(); got != wantWaiters {
				t.Fatalf("Waiters() = %d, want %d", got, wantWaiters)
			}
		})
	}
}

func TestFakeClock_FiresOnlyDue(t *testing.T) {
	f := clocks.NewFakeClock(testStart)
	long := f.After(time.Hour)
	short := f.After(time.Second)
	f.Advance(time.Minute)
	if _, ok := testReceive(short); !ok {
		t.Fatal("short must fire")
	}
	if _, ok := testReceive(long); ok || f.Waiters() != 1 {
		t.Fatalf("long must keep waiting (waiters=%d)", f.Waiters())
	}
	f.Advance(time.Hour)
	if _, ok := testReceive(long); !ok {
		t.Fatal("long must fire")
	}
	if _, ok := testReceive(short); ok {
		t.Fatal("short must fire only once")
	}
}

func TestFakeClock_Concurrent(t *testing.T) {
	f := clocks.NewFakeClock(testStart)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { <-f.After(time.Second) })
	}
	for f.Waiters() < 8 {
		time.Sleep(time.Millisecond)
	}
	f.Advance(time.Second)
	wg.Wait()
}
