package ctxs

import (
	"context"
	"log/slog"
	"slices"
)

type attrsKeyType struct{ _ byte }

var attrsKey = &attrsKeyType{}

// reservedKeys 는 컨텍스트 속성으로 추가할 수 없는 키이다.
// 별도로 관리되는 값(요청 ID, 앱 정보)이 로그에 중복되는 것을 막기 위함이다.
var reservedKeys = []string{"request_id", "app_id", "instance_id", "stage"}

func reserved(key string) bool {
	return slices.Contains(reservedKeys, key)
}

// WithAttr 는 로그에 붙일 속성을 추가한 하위 컨텍스트를 반환한다. 추가한 속성은 상위 컨텍스트에는 보이지 않는다.
//
// 같은 키가 이미 있으면 값만 바뀌고 순서는 처음 등장한 자리를 유지한다.
// 빈 키와 예약 키(request_id, app_id, instance_id, stage)는 무시하고 ctx 를 그대로 반환한다.
// value 는 slog.Any 로 변환한다.
func WithAttr(ctx context.Context, key string, value any) context.Context {
	if key == "" || reserved(key) {
		return ctx
	}
	return context.WithValue(ctx, attrsKey, addAttr(Attrs(ctx), slog.Any(key, value)))
}

// Attrs 는 컨텍스트에 추가된 속성을 추가한 순서대로 반환한다. 없으면 nil 이다.
//
// 반환한 슬라이스는 복사 없이 컨텍스트가 가진 것을 그대로 돌려주므로 읽기 전용이다. 수정하면 안 된다.
// (로그 핸들러가 호출마다 읽으므로 읽기 비용을 일정하게 유지하기 위함)
func Attrs(ctx context.Context) []slog.Attr {
	attrs, _ := ctx.Value(attrsKey).([]slog.Attr)
	return attrs
}

// addAttr 는 base 를 바꾸지 않고 a 를 반영한 새 슬라이스를 반환한다.
func addAttr(base []slog.Attr, a slog.Attr) []slog.Attr {
	for i := range base {
		if base[i].Key == a.Key {
			out := make([]slog.Attr, len(base))
			copy(out, base)
			out[i] = a
			return out
		}
	}
	out := make([]slog.Attr, len(base)+1)
	copy(out, base)
	out[len(base)] = a
	return out
}
