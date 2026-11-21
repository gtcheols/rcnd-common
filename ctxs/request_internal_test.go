package ctxs

import (
	"context"
	"errors"
	"testing"
)

// ID 생성에 실패해도 요청 처리를 막지 않고 request_id 없이 컨텍스트를 반환한다.
func TestNewRequest_GenerationFailure(t *testing.T) {
	orig := newRequestID
	newRequestID = func() (string, error) { return "", errors.New("no entropy") }
	t.Cleanup(func() { newRequestID = orig })

	parent := context.WithValue(context.Background(), attrsKey, []string(nil))
	ctx := NewRequest(parent)
	if ctx != parent {
		t.Error("실패 시 parent 를 그대로 반환해야 한다")
	}
	if got := RequestID(ctx); got != "" {
		t.Errorf("request_id = %q", got)
	}
	// 지정한 ID 는 생성기를 거치지 않으므로 실패와 무관하게 동작한다.
	if got := RequestID(NewRequest(context.Background(), WithRequestID("r1"))); got != "r1" {
		t.Errorf("지정한 ID = %q", got)
	}
}
