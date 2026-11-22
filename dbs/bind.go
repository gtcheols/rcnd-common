package dbs

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// part : 파싱한 SQL 의 조각. 리터럴 또는 :name 파라미터
type part struct {
	lit   string
	name  string // 비어 있으면 리터럴
	param bool
}

// parsedQuery : :name 을 찾아 조각으로 나눈 SQL. 플레이스홀더 형식과 무관하므로 DB 별 캐시에 저장한다.
type parsedQuery struct {
	parts []part
	names int // 파라미터 개수 (반복 포함)
}

func isNameStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isNameChar(c byte) bool { return isNameStart(c) || (c >= '0' && c <= '9') }

// parseSQL : SQL 에서 :name 파라미터를 찾는다.
// 작은따옴표 문자열(” 이스케이프 포함), 큰따옴표·백틱 식별자, -- 주석, /* */ 주석, ::(PostgreSQL 캐스트)는 건너뛴다.
// 백슬래시 이스케이프는 해석하지 않는다. (표준 SQL 문자열 규칙)
func parseSQL(s string) *parsedQuery {
	pq := &parsedQuery{}
	litStart := 0
	flush := func(end int) {
		if end > litStart {
			pq.parts = append(pq.parts, part{lit: s[litStart:end]})
		}
	}

	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '\'' || c == '"' || c == '`':
			i = skipQuoted(s, i, c)
		case c == '-' && i+1 < len(s) && s[i+1] == '-':
			i = skipLine(s, i)
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				i = len(s)
			} else {
				i += 2 + end + 2
			}
		case c == ':' && i+1 < len(s) && s[i+1] == ':':
			i += 2
		case c == ':' && i+1 < len(s) && isNameStart(s[i+1]):
			j := i + 2
			for j < len(s) && isNameChar(s[j]) {
				j++
			}
			flush(i)
			pq.parts = append(pq.parts, part{name: s[i+1 : j], param: true})
			pq.names++
			litStart = j
			i = j
		default:
			i++
		}
	}
	flush(len(s))
	return pq
}

// skipQuoted : 따옴표 문자열을 건너뛴 다음 위치. 같은 따옴표 두 개는 이스케이프이다.
func skipQuoted(s string, i int, q byte) int {
	i++
	for i < len(s) {
		if s[i] == q {
			if i+1 < len(s) && s[i+1] == q {
				i += 2
				continue
			}
			return i + 1
		}
		i++
	}
	return len(s)
}

func skipLine(s string, i int) int {
	for i < len(s) && s[i] != '\n' {
		i++
	}
	return i
}

// bindQuery : SQL 을 파싱(캐시 사용)하고 params 로 위치 파라미터 SQL 과 값 목록을 만든다.
func (d *DB) bindQuery(sqlText string, params any) (string, []any, error) {
	pq, ok := d.parsed.Get(sqlText)
	if !ok {
		pq = parseSQL(sqlText)
		d.parsed.Put(sqlText, pq)
	}
	if pq.names == 0 {
		return sqlText, nil, nil
	}

	src, err := newParamSource(params)
	if err != nil {
		return "", nil, err
	}

	var sb strings.Builder
	sb.Grow(len(sqlText) + pq.names*3)
	args := make([]any, 0, pq.names)
	n := 0
	placeholder := func() {
		n++
		if d.style == Dollar {
			sb.WriteByte('$')
			sb.WriteString(strconv.Itoa(n))
		} else {
			sb.WriteByte('?')
		}
	}

	for _, p := range pq.parts {
		if !p.param {
			sb.WriteString(p.lit)
			continue
		}
		v, ok := src.get(p.name)
		if !ok {
			return "", nil, fmt.Errorf("%w: :%s", ErrMissingParam, p.name)
		}
		if list, isList := asList(v); isList {
			if len(list) == 0 {
				return "", nil, fmt.Errorf("%w: :%s", ErrEmptyInList, p.name)
			}
			for i, e := range list {
				if i > 0 {
					sb.WriteString(", ")
				}
				placeholder()
				args = append(args, e)
			}
			continue
		}
		placeholder()
		args = append(args, v)
	}
	return sb.String(), args, nil
}

// asList : []byte 를 제외한 슬라이스·배열을 원소 목록으로 바꾼다.
func asList(v any) ([]any, bool) {
	switch x := v.(type) {
	case nil, []byte, string:
		return nil, false
	case []any:
		return x, true
	case []string:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out, true
	case []int:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out, true
	case []int64:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out, true
	}
	rv := reflect.ValueOf(v)
	if k := rv.Kind(); k != reflect.Slice && k != reflect.Array {
		return nil, false
	}
	if rv.Type().Elem().Kind() == reflect.Uint8 { // 이름 있는 byte 슬라이스도 하나의 값
		return nil, false
	}
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}

// paramSource : params 에서 이름으로 값을 찾는다.
type paramSource struct {
	m  map[string]any
	sv reflect.Value // struct (포인터는 풀어 둠)
	pl *structPlan
}

func newParamSource(params any) (paramSource, error) {
	switch p := params.(type) {
	case nil:
		return paramSource{}, nil
	case map[string]any:
		return paramSource{m: p}, nil
	}
	rv := reflect.ValueOf(params)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return paramSource{}, nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Map && rv.Type().Key().Kind() == reflect.String {
		m := make(map[string]any, rv.Len())
		for _, k := range rv.MapKeys() {
			m[k.String()] = rv.MapIndex(k).Interface()
		}
		return paramSource{m: m}, nil
	}
	if rv.Kind() != reflect.Struct {
		return paramSource{}, fmt.Errorf("%w: params must be a map[string]any, struct or nil, got %T", ErrMissingParam, params)
	}
	return paramSource{sv: rv, pl: planFor(rv.Type())}, nil
}

func (s paramSource) get(name string) (any, bool) {
	if s.m != nil {
		v, ok := s.m[name]
		return v, ok
	}
	if s.pl == nil {
		return nil, false
	}
	f, ok := s.pl.byName[strings.ToLower(name)]
	if !ok {
		return nil, false
	}
	fv, err := s.sv.FieldByIndexErr(f.index)
	if err != nil { // nil 임베디드 포인터
		return nil, false
	}
	return fv.Interface(), true
}
