package ctxs

import (
	"context"
	"time"
)

// ChildOption 은 NewChild 의 옵션이다.
type ChildOption func(*childConfig)

type childConfig struct {
	timeout     time.Duration
	hasTimeout  bool
	deadline    time.Time
	hasDeadline bool
}

// ChildTimeout 은 하위 컨텍스트에 제한 시간을 둔다.
func ChildTimeout(d time.Duration) ChildOption {
	return func(c *childConfig) { c.timeout, c.hasTimeout = d, true }
}

// ChildDeadline 은 하위 컨텍스트에 마감 시각을 둔다.
// ChildTimeout 과 함께 주거나 상위에 더 이른 마감이 있으면 가장 이른 쪽이 적용된다.
func ChildDeadline(t time.Time) ChildOption {
	return func(c *childConfig) { c.deadline, c.hasDeadline = t, true }
}

// NewChild 는 parent 를 기준으로 하위 컨텍스트를 만든다.
//
//   - 상위의 값(앱 정보, 요청 ID, 속성, WithValue 값)을 모두 이어받는다.
//   - 상위가 취소되면 하위도 취소된다. 하위의 취소는 상위에 영향을 주지 않는다.
//   - 취소 함수는 항상 nil 이 아니다. ChildTimeout, ChildDeadline 이 없어도 하위만의 취소를 만들 수 있다.
//     자원을 해제하기 위해 반드시 호출해야 한다(defer cancel()).
//
// 취소·마감 분리가 필요할 때만 쓴다. 속성은 WithAttr 로 추가한다. 필요 없으면 받은 컨텍스트를 그대로 넘긴다.
//
//	ctx, cancel := ctxs.NewChild(ctx, ctxs.ChildTimeout(5*time.Second))
//	defer cancel()
func NewChild(parent context.Context, opts ...ChildOption) (context.Context, context.CancelFunc) {
	if len(opts) == 0 {
		return context.WithCancel(parent) // 옵션이 없으면 설정 구조체를 만들지 않는다.
	}
	var cfg childConfig
	for _, o := range opts {
		o(&cfg)
	}

	if !cfg.hasTimeout && !cfg.hasDeadline {
		return context.WithCancel(parent)
	}
	var deadline time.Time
	switch {
	case cfg.hasTimeout && cfg.hasDeadline:
		deadline = time.Now().Add(cfg.timeout)
		if cfg.deadline.Before(deadline) {
			deadline = cfg.deadline
		}
	case cfg.hasTimeout:
		deadline = time.Now().Add(cfg.timeout)
	default:
		deadline = cfg.deadline
	}
	return context.WithDeadline(parent, deadline)
}
