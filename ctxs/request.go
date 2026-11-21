package ctxs

import (
	"context"

	"github.com/google/uuid"
)

type requestIDKeyType struct{ _ byte }

var requestIDKey = &requestIDKeyType{}

// newRequestID 는 요청 ID 생성 함수이다. 테스트에서 생성 실패를 재현하기 위해 변수로 둔다.
var newRequestID = func() (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// RequestOption 은 NewRequest 의 옵션이다.
type RequestOption func(*requestConfig)

type requestConfig struct {
	id string
}

// WithRequestID 는 자동 생성 대신 지정한 요청 ID를 쓴다. 외부에서 받은 값을 이어갈 때 쓰며 형식은 검사하지 않는다.
// 빈 문자열이면 자동 생성한다.
func WithRequestID(id string) RequestOption {
	return func(c *requestConfig) { c.id = id }
}

// NewRequest 는 새 요청을 시작하는 컨텍스트를 반환한다. 항상 request_id 를 부여한다.
//
// 옵션이 없으면 uuid v7 을 자동 생성한다. 요청이 들어오는 지점(HTTP 핸들러, 이벤트 수신 등)에서 호출한다.
// 이미 요청 ID가 있는 컨텍스트에 다시 호출하면 다른 요청이 시작되는 것이므로 새 ID가 부여된다.
// 같은 요청을 이어가려면 받은 컨텍스트를 그대로 쓰거나 Child 를 쓴다.
//
// 취소는 parent 를 따르며 NewRequest 는 취소 함수를 만들지 않는다.
// ID 생성에 실패하면(난수 생성 실패) 요청 처리를 막지 않기 위해 request_id 없이 parent 를 그대로 반환한다.
func NewRequest(parent context.Context, opts ...RequestOption) context.Context {
	var cfg requestConfig
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.id == "" {
		id, err := newRequestID()
		if err != nil {
			return parent
		}
		cfg.id = id
	}
	return context.WithValue(parent, requestIDKey, cfg.id)
}

// RequestID 는 컨텍스트의 요청 ID를 반환한다. 없으면 "" 이다.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}
