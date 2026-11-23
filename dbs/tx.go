package dbs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync/atomic"
)

// TxOption : RunTx 의 옵션. 새 트랜잭션을 시작할 때만 적용한다.
type TxOption func(*sql.TxOptions)

// WithIsolation : 격리 수준을 지정한다.
func WithIsolation(l sql.IsolationLevel) TxOption {
	return func(o *sql.TxOptions) { o.Isolation = l }
}

// WithReadOnly : 읽기 전용 트랜잭션으로 시작한다.
func WithReadOnly(on bool) TxOption {
	return func(o *sql.TxOptions) { o.ReadOnly = on }
}

// txKey : 컨텍스트에 트랜잭션을 담는 키. *DB 를 포함하므로 여러 DB 를 쓰는 앱에서 서로 다른 DB 의 트랜잭션이 섞이지 않는다.
// 이 패키지 밖에서는 만들 수 없다.
type txKey struct{ db *DB }

// txState : 진행 중인 트랜잭션
type txState struct {
	tx           *sql.Tx
	rollbackOnly atomic.Bool // 참여한 RunTx 가 실패하면 표시. 바깥이 커밋하지 못한다
	done         atomic.Bool // 커밋 또는 롤백을 시작함. 이후 같은 컨텍스트로 실행하는 쿼리는 트랜잭션을 쓰지 않는다
}

// activeTx : 컨텍스트에 있는 이 DB 의 진행 중인 트랜잭션. 없거나 이미 끝났으면 nil
func (d *DB) activeTx(ctx context.Context) *txState {
	if st, ok := ctx.Value(txKey{d}).(*txState); ok && !st.done.Load() {
		return st
	}
	return nil
}

// RunTx : fn 을 트랜잭션 안에서 실행한다. fn 에 넘기는 ctx 로 실행하는 쿼리 함수(Select, Update 등)는 모두 이 트랜잭션을 쓴다.
//
//   - 이 DB 의 진행 중인 트랜잭션이 컨텍스트에 없으면 BeginTx 로 시작하고, fn 이 nil 을 반환하면 커밋한다.
//   - 이미 있으면 참여한다. 새로 시작하지 않고 fn(ctx) 를 그대로 실행하며 opts 는 무시한다.
//     참여한 fn 이 오류를 반환하면 롤백 전용으로 표시하여, 바깥이 그 오류를 무시하고 nil 을 반환해도
//     커밋하지 않고 롤백한 뒤 ErrRollbackOnly 를 반환한다. (부분 롤백은 지원하지 않는다)
//   - fn 이 오류를 반환하면 롤백하고 그 오류를 반환한다. panic 하면 롤백한 뒤 panic 을 다시 던진다.
//   - 컨텍스트가 취소되면 database/sql 이 롤백한다.
//
// 주의: fn 이 반환하면 트랜잭션이 끝난다. fn 안에서 시작한 고루틴이 fn 반환 뒤에 그 ctx 로 쿼리하면
// 트랜잭션 밖에서(연결에서 직접) 실행되므로, fn 반환 전에 모든 작업을 끝내야 한다.
func RunTx(ctx context.Context, db *DB, fn func(ctx context.Context) error, opts ...TxOption) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if st := db.activeTx(ctx); st != nil {
		return joinTx(ctx, st, fn)
	}

	o := &sql.TxOptions{}
	for _, opt := range opts {
		opt(o)
	}
	tx, err := db.sql.BeginTx(ctx, o)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrQueryFail, err)
	}
	st := &txState{tx: tx}

	finished := false
	defer func() {
		if !finished { // panic 또는 runtime.Goexit
			st.done.Store(true)
			db.rollback(ctx, tx)
		}
	}()

	err = fn(context.WithValue(ctx, txKey{db}, st))
	st.done.Store(true)
	finished = true

	switch {
	case err != nil:
		db.rollback(ctx, tx)
		return err
	case st.rollbackOnly.Load():
		db.rollback(ctx, tx)
		return ErrRollbackOnly
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit: %w", ErrQueryFail, err)
	}
	return nil
}

// joinTx : 진행 중인 트랜잭션에 참여한다.
func joinTx(ctx context.Context, st *txState, fn func(ctx context.Context) error) error {
	ok := false
	defer func() {
		if !ok { // panic : 바깥 RunTx 가 롤백하지만 중간에서 recover 되는 경우에도 커밋되지 않도록 표시한다
			st.rollbackOnly.Store(true)
		}
	}()
	err := fn(ctx)
	ok = true
	if err != nil {
		st.rollbackOnly.Store(true)
	}
	return err
}

// rollback : 롤백한다. 실패는 로그로 남기며, 이미 끝난 트랜잭션(취소로 database/sql 이 롤백함)은 오류로 보지 않는다.
func (d *DB) rollback(ctx context.Context, tx *sql.Tx) {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		d.errorLog(ctx, "db rollback failed", "err", err.Error())
	}
}
