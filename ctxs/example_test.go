package ctxs_test

import (
	"context"
	"fmt"
	"time"

	"rcnd-proj.com/rcnd-common/ctxs"
)

func ExampleNewRequest() {
	// 요청이 들어오는 지점에서 한 번 만든다. 외부에서 받은 ID가 있으면 이어서 쓴다.
	ctx := ctxs.NewRequest(context.Background(), ctxs.WithRequestID("req-1"))
	fmt.Println(ctxs.RequestID(ctx))
	// Output: req-1
}

func ExampleChild() {
	ctx := ctxs.NewRequest(context.Background(), ctxs.WithRequestID("req-1"))

	// 하위 모듈에 요청할 때 마감과 속성을 분리한다. 필요 없으면 받은 ctx 를 그대로 넘긴다.
	sub, cancel := ctxs.Child(ctx, ctxs.Timeout(5*time.Second), ctxs.Attr("module", "sync"))
	defer cancel()

	fmt.Println(ctxs.RequestID(sub), len(ctxs.Attrs(sub)), len(ctxs.Attrs(ctx)))
	// Output: req-1 1 0
}

func ExampleKey() {
	type user struct{ Name string }
	userKey := ctxs.NewKey[user]("user")

	ctx := ctxs.WithValue(context.Background(), userKey, user{Name: "kim"})
	u, ok := ctxs.Value(ctx, userKey)
	fmt.Println(u.Name, ok)
	// Output: kim true
}
