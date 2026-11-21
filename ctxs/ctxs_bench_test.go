package ctxs_test

import (
	"context"
	"testing"
	"time"

	"rcnd-proj.com/rcnd-common/ctxs"
)

// NFR-P1: Child 생성 (표준 context 직접 사용과 비교)
func BenchmarkStdWithCancel(b *testing.B) {
	parent := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_, cancel := context.WithCancel(parent)
		cancel()
	}
}

func BenchmarkStdWithTimeout(b *testing.B) {
	parent := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_, cancel := context.WithTimeout(parent, time.Hour)
		cancel()
	}
}

func BenchmarkChild_NoOptions(b *testing.B) {
	parent := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_, cancel := ctxs.Child(parent)
		cancel()
	}
}

func BenchmarkChild_Timeout(b *testing.B) {
	parent := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_, cancel := ctxs.Child(parent, ctxs.Timeout(time.Hour))
		cancel()
	}
}

func BenchmarkChild_TimeoutAndAttr(b *testing.B) {
	parent := ctxs.WithAttr(context.Background(), "a", 1)
	b.ReportAllocs()
	for b.Loop() {
		_, cancel := ctxs.Child(parent, ctxs.Timeout(time.Hour), ctxs.Attr("module", "sync"))
		cancel()
	}
}

// NFR-P2: 값 조회
func BenchmarkValue(b *testing.B) {
	k := ctxs.NewKey[int]("k")
	ctx := ctxs.WithValue(context.Background(), k, 1)
	for range 5 { // 조회 경로가 깊은 경우
		ctx, _ = ctxs.Child(ctx)
	}
	b.ReportAllocs()
	for b.Loop() {
		ctxs.Value(ctx, k)
	}
}

func BenchmarkRequestID(b *testing.B) {
	ctx := ctxs.NewRequest(context.Background(), ctxs.WithRequestID("r1"))
	b.ReportAllocs()
	for b.Loop() {
		ctxs.RequestID(ctx)
	}
}

func BenchmarkAttrs(b *testing.B) {
	ctx := ctxs.WithAttr(ctxs.WithAttr(context.Background(), "a", 1), "b", 2)
	b.ReportAllocs()
	for b.Loop() {
		ctxs.Attrs(ctx)
	}
}

func BenchmarkNewRequest(b *testing.B) {
	parent := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		ctxs.NewRequest(parent)
	}
}
