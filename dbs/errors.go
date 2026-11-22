package dbs

import (
	"database/sql"
	"errors"
)

// 센티널 오류. 상세는 fmt.Errorf("%w: ...") 로 덧붙여 반환하므로 errors.Is 로 판단한다.
var (
	// ErrNotFound : SelectOne 의 결과가 0건. sql.ErrNoRows 와 같은 값이다.
	ErrNotFound = sql.ErrNoRows
	// ErrTooManyRows : SelectOne 의 결과가 2건 이상
	ErrTooManyRows = errors.New("dbs: too many rows")
	// ErrQueryFail : 쿼리 실행이나 행 읽기 실패. 드라이버 오류를 함께 감싼다. (errors.As 로 드라이버 오류 타입 확인 가능)
	ErrQueryFail = errors.New("dbs: query failed")
	// ErrMissingParam : SQL 의 :name 에 해당하는 값이 없음
	ErrMissingParam = errors.New("dbs: missing param")
	// ErrEmptyInList : 슬라이스 파라미터가 비어 있음
	ErrEmptyInList = errors.New("dbs: empty list param")
	// ErrDuplicateParam : 빌더에서 같은 이름을 다른 값으로 두 번 지정
	ErrDuplicateParam = errors.New("dbs: duplicate param")
	// ErrUnmappedColumn : 매핑할 필드가 없는 컬럼이 결과에 있음
	ErrUnmappedColumn = errors.New("dbs: unmapped column")
	// ErrRollbackOnly : 안쪽 RunTx 가 실패하여 바깥이 커밋할 수 없음
	ErrRollbackOnly = errors.New("dbs: transaction is rollback-only")
	// ErrInvalidConfig : LoadConfig, Open 의 설정이 해석되지 않거나 필수 항목이 빠짐 (비밀번호와 DSN 은 메시지에 포함하지 않는다)
	ErrInvalidConfig = errors.New("dbs: invalid config")
	// ErrInvalidIdentifier : CheckTables 에 허용되지 않는 테이블 이름
	ErrInvalidIdentifier = errors.New("dbs: invalid identifier")
	// ErrTableUnavailable : CheckTables 에서 테이블이 없거나 접근할 수 없음
	ErrTableUnavailable = errors.New("dbs: table unavailable")
)
