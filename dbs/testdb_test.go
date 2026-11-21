package dbs_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	_ "modernc.org/sqlite" // 테스트 전용 드라이버 (cgo 불필요)
)

// openTestDB 는 테스트마다 독립된 메모리 sqlite DB 를 연다.
// 공유 메모리 DSN 은 테스트 이름으로 구분하여 병렬 테스트 간 간섭을 막는다.
func openTestDB(t testing.TB) *sql.DB {
	t.Helper()
	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=memory&cache=shared", name))
	if err != nil {
		t.Fatalf("sqlite 열기 실패: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestOpenTestDB(t *testing.T) {
	db := openTestDB(t)
	var v int
	if err := db.QueryRowContext(context.Background(), "SELECT 1").Scan(&v); err != nil || v != 1 {
		t.Fatalf("SELECT 1 = %d, err = %v", v, err)
	}
}
