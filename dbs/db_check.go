package dbs

import (
	"context"
	"errors"
	"fmt"
	"regexp"
)

// 테이블 이름 : 식별자 또는 스키마.식별자 (이름을 SQL 에 직접 넣으므로 이 형식만 허용한다)
var reTableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

// CheckTables : 각 테이블에 SELECT 1 FROM <table> WHERE 1 = 0 을 실행하여 존재와 접근 가능 여부를 확인한다.
// (DB별 카탈로그 조회 문법에 의존하지 않기 위함) 허용되지 않는 이름은 ErrInvalidIdentifier,
// 실패한 테이블은 모아서 ErrTableUnavailable(테이블 이름과 원인 포함)로 반환한다.
func (d *DB) CheckTables(ctx context.Context, names ...string) error {
	for _, n := range names {
		if !reTableName.MatchString(n) {
			return fmt.Errorf("%w: %q", ErrInvalidIdentifier, n)
		}
	}

	var failed []error
	for _, n := range names {
		rows, err := d.sql.QueryContext(ctx, "SELECT 1 FROM "+n+" WHERE 1 = 0")
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", n, err))
			continue
		}
		if err := rows.Close(); err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", n, err))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%w: %w", ErrTableUnavailable, errors.Join(failed...))
	}
	return nil
}
