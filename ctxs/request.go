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

// WithRequestID 는 요청 ID를 부여한 하위 컨텍스트를 반환한다. 새 요청을 시작하는 지점에서 호출한다.
//
// id 가 비어 있으면 uuid v7 을 자동 생성한다. 외부에서 받은 값(헤더 등)을 이어갈 때는 그 값을 넘기며 형식은 검사하지 않는다.
//
//	ctx = ctxs.WithRequestID(r.Context(), r.Header.Get("X-Request-ID")) // 헤더가 없으면 자동 생성
//
// 이미 요청 ID가 있는 컨텍스트에 다시 호출하면 다른 요청이 시작되는 것이므로 새 ID로 바뀐다.
// 같은 요청을 이어가려면 받은 컨텍스트를 그대로 쓰거나 NewChild 를 쓴다.
//
// 취소는 ctx 를 따르며 취소 함수를 만들지 않는다. ctx 의 값과 속성은 그대로 이어받는다.
// ID 생성에 실패하면(난수 생성 실패) 요청 처리를 막지 않기 위해 request_id 없이 ctx 를 그대로 반환한다.
func WithRequestID(ctx context.Context, id string) context.Context {
	if id == "" {
		generated, err := newRequestID()
		if err != nil {
			return ctx
		}
		id = generated
	}
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestID 는 컨텍스트의 요청 ID를 반환한다. 없으면 "" 이다.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}
