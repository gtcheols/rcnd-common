package utils

import (
	"context"
)

type ctxSvc struct {
}

// Ctx 는 문자열 키로 컨텍스트 값을 꺼내는 도우미이다.
//
// Deprecated: 표준 context.WithValue 와 자기 패키지의 비공개 키 타입을 사용한다. 문자열 키는 다른 패키지의 키와 충돌할 수 있다.
// 앱 정보와 요청 ID 는 ctxs 패키지의 함수로 다룬다. 다음 공개 버전에서 제거한다.
var Ctx = ctxSvc{}

func (ctxSvc) GetStr(ctx context.Context, key string) (string, bool) {
	val, ok := ctx.Value(key).(string)
	return val, ok
}

func (ctxSvc) GetStrVal(ctx context.Context, key string) string {
	val, ok := ctx.Value(key).(string)
	return IfThenElse(ok, val, "")
}

func (ctxSvc) GetInt64(ctx context.Context, key string) (int64, bool) {
	val, ok := ctx.Value(key).(int64)
	return val, ok
}

func (ctxSvc) GetInt64Val(ctx context.Context, key string) int64 {
	val, ok := ctx.Value(key).(int64)
	return IfThenElse(ok, val, 0)
}

func (ctxSvc) GetInt32(ctx context.Context, key string) (int32, bool) {
	val, ok := ctx.Value(key).(int32)
	return val, ok
}

func (ctxSvc) GetInt32Val(ctx context.Context, key string) int32 {
	val, ok := ctx.Value(key).(int32)
	return IfThenElse(ok, val, int32(0))
}

func (ctxSvc) GetFloat64(ctx context.Context, key string) (float64, bool) {
	val, ok := ctx.Value(key).(float64)
	return val, ok
}

func (ctxSvc) GetFloat64Val(ctx context.Context, key string) float64 {
	val, ok := ctx.Value(key).(float64)
	return IfThenElse(ok, val, float64(0))
}
