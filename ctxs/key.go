package ctxs

import "context"

// Key 는 컨텍스트에 값을 넣고 꺼낼 때 쓰는 타입 있는 키이다.
//
// 키의 동일성은 포인터로 판단한다. NewKey 가 호출될 때마다 새 키가 만들어지므로
// 다른 패키지나 같은 이름의 키와 충돌하지 않는다. 키는 보통 패키지 수준 변수로 한 번 만든다.
//
//	var userKey = ctxs.NewKey[User]("user")
type Key[T any] struct {
	// name 은 디버깅용이다. 필드가 있어야 크기가 0이 아니므로 서로 다른 키의 주소가 같아지지 않는다.
	name string
}

// NewKey 는 새 키를 만든다. name 은 String 의 결과에만 쓰이며 동일성과 무관하다.
func NewKey[T any](name string) *Key[T] {
	return &Key[T]{name: name}
}

// String 은 키의 이름을 반환한다.
func (k *Key[T]) String() string { return "ctxs.Key(" + k.name + ")" }

// WithValue 는 k 에 v 를 담은 하위 컨텍스트를 반환한다.
func WithValue[T any](ctx context.Context, k *Key[T], v T) context.Context {
	return context.WithValue(ctx, k, v)
}

// Value 는 k 로 저장된 값을 반환한다. 값이 없으면 (zero, false) 이다.
func Value[T any](ctx context.Context, k *Key[T]) (T, bool) {
	v, ok := ctx.Value(k).(T)
	return v, ok
}
