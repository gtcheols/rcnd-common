package dbs

import (
	"database/sql"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// 설정 기본값
const (
	DefaultMaxOpenConns    = 50
	DefaultMaxIdleConns    = 10
	DefaultConnMaxLifetime = 60 * time.Second
	DefaultSlowQuery       = 100 * time.Millisecond
)

// Config : DB 연결 설정. LoadConfig 로 설정 파일의 맵에서 만든다.
type Config struct {
	Type            string            // mysql, postgres, sqlite
	Driver          string            // 등록된 database/sql 드라이버 이름 (비어 있으면 Type 의 후보 중 등록된 첫 드라이버)
	DSN             string            // 지정하면 조립하지 않고 그대로 사용
	Host            string            //
	Port            int               // 0 이면 Type 의 기본 포트
	User            string            //
	Password        string            //
	Name            string            // DB 이름. sqlite 는 파일 경로 또는 :memory:
	Params          map[string]string // 드라이버에 전달할 추가 파라미터
	MaxOpenConns    int               // 기본 50
	MaxIdleConns    int               // 기본 10
	ConnMaxLifetime time.Duration     // 기본 60s
	SlowQuery       time.Duration     // 기본 100ms
	LogParams       bool              // 쿼리 로그에 파라미터 값을 남길지
}

// String : 비밀번호와 DSN 은 *** 로 표시한다. (로그와 오류 메시지에 노출되지 않도록)
func (c Config) String() string {
	mask := func(s string) string {
		if s == "" {
			return ""
		}
		return "***"
	}
	return fmt.Sprintf("Config{type=%s driver=%s dsn=%s host=%s port=%d user=%s password=%s name=%s}",
		c.Type, c.Driver, mask(c.DSN), c.Host, c.Port, c.User, mask(c.Password), c.Name)
}

// GoString : %#v 도 같은 규칙을 따른다.
func (c Config) GoString() string { return c.String() }

// dbType : type 별 규칙
type dbType struct {
	drivers   []string // 드라이버 후보 (우선순위순)
	port      int
	style     PlaceholderStyle
	needsHost bool
}

var dbTypes = map[string]dbType{
	"mysql":    {drivers: []string{"mysql"}, port: 3306, style: Question, needsHost: true},
	"postgres": {drivers: []string{"pgx", "postgres"}, port: 5432, style: Dollar, needsHost: true},
	"sqlite":   {drivers: []string{"sqlite", "sqlite3"}, style: Question},
}

// LoadConfig : 설정 파일의 섹션(map)에서 Config 를 만든다. 값은 설정 로더가 만든 그대로(정수, 실수, 문자열)를 허용한다.
// 알 수 없는 키는 무시하고, 값을 해석할 수 없으면 ErrInvalidConfig(키 이름 포함)를 반환한다.
func LoadConfig(m map[string]any) (Config, error) {
	c := Config{
		MaxOpenConns:    DefaultMaxOpenConns,
		MaxIdleConns:    DefaultMaxIdleConns,
		ConnMaxLifetime: DefaultConnMaxLifetime,
		SlowQuery:       DefaultSlowQuery,
	}

	var err error
	str := func(key string, dst *string) {
		if err != nil {
			return
		}
		if v, ok := m[key]; ok && v != nil {
			s, ok := v.(string)
			if !ok {
				err = fmt.Errorf("%w: %s must be a string", ErrInvalidConfig, key)
				return
			}
			*dst = s
		}
	}
	integer := func(key string, dst *int, min int) {
		if err != nil {
			return
		}
		if v, ok := m[key]; ok && v != nil {
			n, ok := toInt(v)
			if !ok || n < min {
				err = fmt.Errorf("%w: %s must be an integer >= %d", ErrInvalidConfig, key, min)
				return
			}
			*dst = n
		}
	}
	duration := func(key string, dst *time.Duration) {
		if err != nil {
			return
		}
		if v, ok := m[key]; ok && v != nil {
			d, ok := toDuration(v)
			if !ok || d < 0 {
				err = fmt.Errorf("%w: %s must be a duration like 60s", ErrInvalidConfig, key)
				return
			}
			*dst = d
		}
	}

	str("type", &c.Type)
	str("driver", &c.Driver)
	str("dsn", &c.DSN)
	str("host", &c.Host)
	str("user", &c.User)
	str("password", &c.Password)
	str("name", &c.Name)
	integer("port", &c.Port, 0)
	integer("max_open_conns", &c.MaxOpenConns, 0)
	integer("max_idle_conns", &c.MaxIdleConns, 0)
	duration("conn_max_lifetime", &c.ConnMaxLifetime)
	duration("slow_query", &c.SlowQuery)
	if err != nil {
		return Config{}, err
	}

	if v, ok := m["log_params"]; ok && v != nil {
		b, ok := v.(bool)
		if !ok {
			return Config{}, fmt.Errorf("%w: log_params must be a bool", ErrInvalidConfig)
		}
		c.LogParams = b
	}

	if v, ok := m["params"]; ok && v != nil {
		switch p := v.(type) {
		case map[string]string:
			c.Params = p
		case map[string]any:
			c.Params = make(map[string]string, len(p))
			for k, pv := range p {
				c.Params[k] = fmt.Sprint(pv)
			}
		default:
			return Config{}, fmt.Errorf("%w: params must be a map", ErrInvalidConfig)
		}
	}

	if c.Type != "" {
		if _, ok := dbTypes[c.Type]; !ok {
			return Config{}, fmt.Errorf("%w: type %q is not supported (mysql, postgres, sqlite)", ErrInvalidConfig, c.Type)
		}
	}
	return c, nil
}

func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int8:
		return int(n), true
	case int16:
		return int(n), true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case uint:
		return int(n), true
	case uint8:
		return int(n), true
	case uint16:
		return int(n), true
	case uint32:
		return int(n), true
	case uint64:
		return int(n), true
	case float64: // JSON, 일부 설정 로더
		if n == float64(int(n)) {
			return int(n), true
		}
	case float32:
		if n == float32(int(n)) {
			return int(n), true
		}
	case string:
		if i, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
			return i, true
		}
	}
	return 0, false
}

func toDuration(v any) (time.Duration, bool) {
	switch d := v.(type) {
	case time.Duration:
		return d, true
	case string:
		if x, err := time.ParseDuration(strings.TrimSpace(d)); err == nil {
			return x, true
		}
	}
	return 0, false
}

// withDefaults : 0 값인 풀·로그 설정을 기본값으로 채운다. (Config 를 직접 만들어 Open 에 넘기는 경우)
func (c Config) withDefaults() Config {
	if c.MaxOpenConns == 0 {
		c.MaxOpenConns = DefaultMaxOpenConns
	}
	if c.MaxIdleConns == 0 {
		c.MaxIdleConns = DefaultMaxIdleConns
	}
	if c.ConnMaxLifetime == 0 {
		c.ConnMaxLifetime = DefaultConnMaxLifetime
	}
	if c.SlowQuery == 0 {
		c.SlowQuery = DefaultSlowQuery
	}
	return c
}

// resolved : Open 이 쓰는 해석 결과
type resolved struct {
	driver string
	dsn    string
	style  PlaceholderStyle
}

// resolve : 드라이버, DSN, 플레이스홀더 형식을 정한다. 오류 메시지에 비밀번호와 DSN 은 넣지 않는다.
func (c Config) resolve() (resolved, error) {
	var r resolved

	t, known := dbTypes[c.Type]
	if c.Type != "" && !known {
		return r, fmt.Errorf("%w: type %q is not supported (mysql, postgres, sqlite)", ErrInvalidConfig, c.Type)
	}
	if c.Type == "" && (c.DSN == "" || c.Driver == "") {
		return r, fmt.Errorf("%w: type is required (or both dsn and driver)", ErrInvalidConfig)
	}
	r.style = t.style // type 이 없으면 Question

	// 드라이버
	switch {
	case c.Driver != "":
		r.driver = c.Driver
	default:
		registered := sql.Drivers()
		for _, cand := range t.drivers {
			if containsString(registered, cand) {
				r.driver = cand
				break
			}
		}
		if r.driver == "" {
			return r, fmt.Errorf("%w: no registered driver for type %q, import one of %s",
				ErrInvalidConfig, c.Type, strings.Join(t.drivers, ", "))
		}
	}

	// DSN
	if c.DSN != "" {
		r.dsn = c.DSN
		return r, nil
	}
	if c.Name == "" {
		return r, fmt.Errorf("%w: name is required", ErrInvalidConfig)
	}
	if t.needsHost && c.Host == "" {
		return r, fmt.Errorf("%w: host is required for type %q", ErrInvalidConfig, c.Type)
	}
	port := c.Port
	if port == 0 {
		port = t.port
	}

	q := url.Values{}
	for k, v := range c.Params {
		q.Set(k, v)
	}
	query := q.Encode() // 키 이름순

	switch c.Type {
	case "mysql":
		auth := c.User
		if c.Password != "" {
			auth += ":" + c.Password
		}
		if auth != "" {
			auth += "@"
		}
		r.dsn = fmt.Sprintf("%stcp(%s:%d)/%s", auth, c.Host, port, c.Name)
		if query != "" {
			r.dsn += "?" + query
		}
	case "postgres":
		u := url.URL{Scheme: "postgres", Host: fmt.Sprintf("%s:%d", c.Host, port), Path: "/" + c.Name, RawQuery: query}
		switch {
		case c.User != "" && c.Password != "":
			u.User = url.UserPassword(c.User, c.Password)
		case c.User != "":
			u.User = url.User(c.User)
		}
		r.dsn = u.String()
	case "sqlite":
		r.dsn = c.Name
		if query != "" {
			sep := "?"
			if strings.Contains(c.Name, "?") {
				sep = "&"
			}
			r.dsn += sep + query
		}
	}
	return r, nil
}

func containsString(list []string, s string) bool {
	return slices.Contains(list, s)
}
