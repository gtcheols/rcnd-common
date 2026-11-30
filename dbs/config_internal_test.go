package dbs

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLoadConfigDefaultsAndTypes(t *testing.T) {
	c, err := LoadConfig(map[string]any{
		"type": "postgres", "host": "h", "port": 6543, "user": "u", "password": "p", "name": "n",
		"max_open_conns": float64(20), "conn_max_lifetime": "2m", "slow_query": "250ms", "log_params": true,
		"params":  map[string]any{"sslmode": "disable", "n": 3},
		"unknown": "ignored",
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != 6543 || c.MaxOpenConns != 20 || c.MaxIdleConns != DefaultMaxIdleConns ||
		c.ConnMaxLifetime != 2*time.Minute || c.SlowQuery != 250*time.Millisecond || !c.LogParams ||
		c.Params["n"] != "3" || c.Params["sslmode"] != "disable" {
		t.Fatalf("config = %+v", c)
	}

	d, err := LoadConfig(map[string]any{"type": "sqlite", "name": ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	if d.MaxOpenConns != 50 || d.MaxIdleConns != 10 || d.ConnMaxLifetime != 60*time.Second || d.SlowQuery != 100*time.Millisecond || d.LogParams {
		t.Fatalf("defaults = %+v", d)
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	cases := map[string]struct {
		m    map[string]any
		want string // 오류 메시지에 들어 있어야 하는 키 이름
	}{
		"type unsupported":    {map[string]any{"type": "oracle"}, "oracle"},
		"port not number":     {map[string]any{"type": "mysql", "port": "abc"}, "port"},
		"port negative":       {map[string]any{"port": -1}, "port"},
		"duration invalid":    {map[string]any{"conn_max_lifetime": "1d"}, "conn_max_lifetime"},
		"duration negative":   {map[string]any{"slow_query": "-1s"}, "slow_query"},
		"duration wrong type": {map[string]any{"slow_query": true}, "slow_query"},
		"host not string":     {map[string]any{"host": 12}, "host"},
		"log_params bad":      {map[string]any{"log_params": "yes"}, "log_params"},
		"params bad":          {map[string]any{"params": "x"}, "params"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := LoadConfig(c.m)
			if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestResolveDSN(t *testing.T) {
	cases := []struct {
		name  string
		cfg   Config
		dsn   string
		style PlaceholderStyle
	}{
		{"mysql", Config{Type: "mysql", Driver: "x", Host: "h", User: "u", Password: "p", Name: "db", Params: map[string]string{"parseTime": "true", "charset": "utf8"}},
			"u:p@tcp(h:3306)/db?charset=utf8&parseTime=true", Question},
		{"mysql no auth custom port", Config{Type: "mysql", Driver: "x", Host: "h", Port: 3307, Name: "db"}, "tcp(h:3307)/db", Question},
		{"postgres encodes account", Config{Type: "postgres", Driver: "x", Host: "h", User: "u@x", Password: "p/w:d?", Name: "db", Params: map[string]string{"sslmode": "disable", "a": "1"}},
			"postgres://u%40x:p%2Fw%3Ad%3F@h:5432/db?a=1&sslmode=disable", Dollar},
		{"postgres user only", Config{Type: "postgres", Driver: "x", Host: "h", User: "u", Name: "db"}, "postgres://u@h:5432/db", Dollar},
		{"sqlite file", Config{Type: "sqlite", Driver: "x", Name: "/tmp/a.db"}, "/tmp/a.db", Question},
		{"sqlite memory with params", Config{Type: "sqlite", Driver: "x", Name: ":memory:", Params: map[string]string{"_pragma": "foreign_keys(1)"}}, ":memory:?_pragma=foreign_keys%281%29", Question},
		{"sqlite name with query", Config{Type: "sqlite", Driver: "x", Name: "file:a?mode=memory", Params: map[string]string{"cache": "shared"}}, "file:a?mode=memory&cache=shared", Question},
		{"dsn as is", Config{Type: "postgres", Driver: "x", DSN: "host=h dbname=d", Host: "ignored"}, "host=h dbname=d", Dollar},
		{"dsn without type", Config{Driver: "x", DSN: "custom"}, "custom", Question},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := c.cfg.resolve()
			if err != nil {
				t.Fatal(err)
			}
			if r.dsn != c.dsn || r.style != c.style {
				t.Fatalf("dsn = %q (style %v), want %q (style %v)", r.dsn, r.style, c.dsn, c.style)
			}
		})
	}
}

func TestResolveInvalid(t *testing.T) {
	cases := map[string]Config{
		"nothing":               {},
		"dsn without driver":    {DSN: "x"},
		"driver without dsn":    {Driver: "x"},
		"unknown type":          {Type: "oracle", Driver: "x"},
		"no name":               {Type: "sqlite", Driver: "x"},
		"server without host":   {Type: "mysql", Driver: "x", Name: "db"},
		"postgres without host": {Type: "postgres", Driver: "x", Name: "db"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := c.resolve(); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// 드라이버 선택은 sql.Drivers() 에 등록된 이름 중 후보 순서대로 첫 번째이다.
// (이 패키지의 내부 테스트에는 드라이버가 등록되어 있지 않다. 외부 테스트가 sqlite 를 등록하는 것과 별개로 후보 이름만 확인한다.)
func TestResolveDriverSelection(t *testing.T) {
	registered := sql.Drivers()
	has := func(n string) bool { return containsString(registered, n) }

	// 후보가 없는 type 은 import 할 드라이버 이름을 알려 준다
	if !has("mysql") {
		_, err := Config{Type: "mysql", Host: "h", Name: "d"}.resolve()
		if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "mysql") {
			t.Fatalf("err = %v", err)
		}
	}
	if !has("pgx") && !has("postgres") {
		_, err := Config{Type: "postgres", Host: "h", Name: "d"}.resolve()
		if !errors.Is(err, ErrInvalidConfig) || !strings.Contains(err.Error(), "pgx") || !strings.Contains(err.Error(), "postgres") {
			t.Fatalf("err = %v", err)
		}
	}
	// 지정한 driver 는 후보와 무관하게 그대로 쓴다
	r, err := Config{Type: "mysql", Driver: "custom", Host: "h", Name: "d"}.resolve()
	if err != nil || r.driver != "custom" {
		t.Fatalf("driver = %q, err = %v", r.driver, err)
	}
}

func TestConfigStringHidesSecrets(t *testing.T) {
	c := Config{Type: "postgres", Host: "h", User: "u", Password: "s3cret", DSN: "postgres://u:s3cret@h/d", Name: "d"}
	for _, s := range []string{c.String(), c.GoString()} {
		if strings.Contains(s, "s3cret") || !strings.Contains(s, "password=***") || !strings.Contains(s, "dsn=***") {
			t.Fatalf("config string = %q", s)
		}
	}
}
