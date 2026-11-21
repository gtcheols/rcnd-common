package ctxs

import (
	"context"
	"log/slog"
	"time"
)

// Option 은 Child 의 옵션이다.
type Option func(*childConfig)

type childConfig struct {
	timeout     time.Duration
	hasTimeout  bool
	deadline    time.Time
	hasDeadline bool
	attrs       []slog.Attr
}

// Timeout 은 하위 컨텍스트에 제한 시간을 둔다.
func Timeout(d time.Duration) Option {
	return func(c *childConfig) { c.timeout, c.hasTimeout = d, true }
}

// Deadline 은 하위 컨텍스트에 마감 시각을 둔다.
// Timeout 과 함께 주거나 상위에 더 이른 마감이 있으면 가장 이른 쪽이 적용된다.
func Deadline(t time.Time) Option {
	return func(c *childConfig) { c.deadline, c.hasDeadline = t, true }
}

// Attr 은 하위 컨텍스트에 로그 속성을 추가한다. 하위와 그 아래에서만 보인다. 규칙은 WithAttr 와 같다.
func Attr(key string, value any) Option {
	return func(c *childConfig) { c.attrs = append(c.attrs, slog.Any(key, value)) }
}

// Child 는 parent 를 기준으로 하위 컨텍스트를 만든다.
//
//   - 상위의 값(앱 정보, 요청 ID, 속성, WithValue 값)을 모두 이어받는다.
//   - 상위가 취소되면 하위도 취소된다. 하위의 취소는 상위에 영향을 주지 않는다.
//   - 취소 함수는 항상 nil 이 아니다. Timeout, Deadline 이 없어도 하위만의 취소를 만들 수 있다.
//     자원을 해제하기 위해 반드시 호출해야 한다(defer cancel()).
//
// 취소·마감 분리나 속성 추가가 필요할 때만 쓴다. 필요 없으면 받은 컨텍스트를 그대로 넘긴다.
//
//	ctx, cancel := ctxs.Child(ctx, ctxs.Timeout(5*time.Second), ctxs.Attr("module", "sync"))
//	defer cancel()
func Child(parent context.Context, opts ...Option) (context.Context, context.CancelFunc) {
	if len(opts) == 0 {
		return context.WithCancel(parent) // 옵션이 없으면 설정 구조체를 만들지 않는다.
	}
	var cfg childConfig
	for _, o := range opts {
		o(&cfg)
	}

	ctx := parent
	if len(cfg.attrs) > 0 {
		// 속성을 모두 반영한 뒤 컨텍스트 값을 한 번만 만든다.
		attrs, changed := Attrs(parent), false
		for _, a := range cfg.attrs {
			if a.Key == "" || reserved(a.Key) {
				continue
			}
			attrs, changed = addAttr(attrs, a), true
		}
		if changed {
			ctx = context.WithValue(parent, attrsKey, attrs)
		}
	}

	if !cfg.hasTimeout && !cfg.hasDeadline {
		return context.WithCancel(ctx)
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
	return context.WithDeadline(ctx, deadline)
}
