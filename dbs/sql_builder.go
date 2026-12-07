package dbs

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"
)

// P : 빌더에 넘기는 파라미터 묶음
type P = map[string]any

// SQLBuilder : 동적 SQL 을 문자열 이어붙이기 없이 만드는 도구. SQL 조각과 파라미터를 함께 모으되 값을 SQL 에 넣지 않는다.
//
// 조각(fragment, cond, assign, expr)은 반드시 개발자가 소스에 쓴 상수 문자열이어야 한다.
// 사용자 입력을 조각에 넣으면 SQL 인젝션이 된다. 값은 항상 P 로 넘긴다.
//
// Add, Where, Set 은 호출한 순서대로 SQL 에 붙으므로 SQL 의 순서(SET 다음 WHERE)대로 호출한다.
// OrderBy, Limit, Offset 은 호출 순서와 관계없이 항상 끝에 붙는다.
// 빌더는 한 번 쓰고 버리며 동시 사용은 지원하지 않는다.
//
//	b := dbs.NewSQLBuilder("SELECT id, name FROM users")
//	b.WhereIf(status != "", "status = :status", dbs.P{"status": status})
//	b.OrderBy("created_at DESC").Limit(20).Offset(40)
//	sql, params, err := b.Build()
type SQLBuilder struct {
	sb       strings.Builder
	params   map[string]any
	hasWhere bool
	hasSet   bool
	orderBy  string
	limit    *int
	offset   *int
	errs     []error
}

// NewSQLBuilder : 시작 SQL 을 지정한다. 쿼리 이름 주석(/* 이름 */)도 넣을 수 있다.
// (예: NewSQLBuilder("/* user.search */ SELECT ..."))
func NewSQLBuilder(base string) *SQLBuilder {
	b := &SQLBuilder{params: map[string]any{}}
	b.sb.WriteString(strings.TrimSpace(base))
	return b
}

func (b *SQLBuilder) write(s string) {
	if b.sb.Len() > 0 {
		b.sb.WriteByte(' ')
	}
	b.sb.WriteString(s)
}

// merge : 파라미터를 모은다. 같은 이름을 다른 값으로 두 번 넘기면 ErrDuplicateParam 이다. (같은 값이면 허용)
func (b *SQLBuilder) merge(ps []P) {
	for _, p := range ps {
		for k, v := range p {
			if old, ok := b.params[k]; ok && !reflect.DeepEqual(old, v) {
				b.errs = append(b.errs, fmt.Errorf("%w: :%s", ErrDuplicateParam, k))
				continue
			}
			b.params[k] = v
		}
	}
}

// Add : 조각을 공백으로 이어 붙이고 파라미터를 모은다.
func (b *SQLBuilder) Add(fragment string, p ...P) *SQLBuilder {
	b.write(strings.TrimSpace(fragment))
	b.merge(p)
	return b
}

// Where : 조건을 붙인다. 첫 조건은 WHERE, 이후는 AND 로 잇는다. 각 조건은 괄호로 감싸 우선순위 오류를 막는다.
func (b *SQLBuilder) Where(cond string, p ...P) *SQLBuilder {
	kw := "AND"
	if !b.hasWhere {
		kw, b.hasWhere = "WHERE", true
	}
	b.write(kw + " (" + strings.TrimSpace(cond) + ")")
	b.merge(p)
	return b
}

// WhereIf : ok 일 때만 Where 를 적용한다.
func (b *SQLBuilder) WhereIf(ok bool, cond string, p ...P) *SQLBuilder {
	if ok {
		b.Where(cond, p...)
	}
	return b
}

// Set : UPDATE 의 SET 절에 항목을 쉼표로 이어 붙인다.
func (b *SQLBuilder) Set(assign string, p ...P) *SQLBuilder {
	a := strings.TrimSpace(assign)
	if !b.hasSet {
		b.hasSet = true
		b.write("SET " + a)
	} else {
		b.sb.WriteString(", ")
		b.sb.WriteString(a)
	}
	b.merge(p)
	return b
}

// SetIf : ok 일 때만 Set 을 적용한다.
func (b *SQLBuilder) SetIf(ok bool, assign string, p ...P) *SQLBuilder {
	if ok {
		b.Set(assign, p...)
	}
	return b
}

// OrderBy : 정렬 절을 지정한다. 상수 문자열만 넘기는 것을 전제한다. 여러 번 호출하면 마지막 것만 쓴다.
func (b *SQLBuilder) OrderBy(expr string) *SQLBuilder {
	b.orderBy = strings.TrimSpace(expr)
	return b
}

// Limit : 값은 파라미터(:_limit)로 넘긴다. 음수이면 Build 가 오류를 반환한다.
func (b *SQLBuilder) Limit(n int) *SQLBuilder {
	if n < 0 {
		b.errs = append(b.errs, errors.New("dbs: limit must not be negative"))
		return b
	}
	b.limit = &n
	return b
}

// Offset : 값은 파라미터(:_offset)로 넘긴다. 음수이면 Build 가 오류를 반환한다.
func (b *SQLBuilder) Offset(n int) *SQLBuilder {
	if n < 0 {
		b.errs = append(b.errs, errors.New("dbs: offset must not be negative"))
		return b
	}
	b.offset = &n
	return b
}

// Build : SQL 과 파라미터를 반환한다. 체인 중에 생긴 오류는 여기서 반환한다. (ErrDuplicateParam 등)
func (b *SQLBuilder) Build() (string, map[string]any, error) {
	if len(b.errs) > 0 {
		return "", nil, errors.Join(b.errs...)
	}

	var sb strings.Builder
	sb.WriteString(b.sb.String())
	params := make(map[string]any, len(b.params)+2)
	maps.Copy(params, b.params)
	if b.orderBy != "" {
		sb.WriteString(" ORDER BY ")
		sb.WriteString(b.orderBy)
	}
	if b.limit != nil {
		sb.WriteString(" LIMIT :_limit")
		params["_limit"] = *b.limit
	}
	if b.offset != nil {
		sb.WriteString(" OFFSET :_offset")
		params["_offset"] = *b.offset
	}
	return sb.String(), params, nil
}
