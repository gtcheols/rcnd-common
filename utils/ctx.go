package utils

import (
	"context"
)

type ctxSvc struct {
}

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
