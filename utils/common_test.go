package utils

import (
	"fmt"
	"testing"
)

func TestIfThenElse(t *testing.T) {
	if got := IfThenElse(true, "a", "b"); got != "a" {
		t.Errorf("true: %q", got)
	}
	if got := IfThenElse(false, 1, 2); got != 2 {
		t.Errorf("false: %d", got)
	}
	// 두 인자가 모두 먼저 계산된다(문서 주석의 주의 사항).
	calls := 0
	f := func(v int) int { calls++; return v }
	IfThenElse(true, f(1), f(2))
	if calls != 2 {
		t.Errorf("인자 계산 횟수 = %d; want 2", calls)
	}
}

func TestNewUUID(t *testing.T) {
	a, b := NewUUID(), NewUUID()
	if len(a) != 36 || a[14] != '4' { // uuid v4 문자열 형식
		t.Errorf("NewUUID = %q", a)
	}
	if a == b {
		t.Error("연속 생성한 UUID 가 같다")
	}
}

func ExampleIfThenElse() {
	n := 3
	fmt.Println(IfThenElse(n > 0, "positive", "non-positive"))
	// Output: positive
}
