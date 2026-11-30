package dbs

import (
	"errors"
	"reflect"
	"testing"
)

func newTestBindDB(style PlaceholderStyle) *DB {
	return newDB(nil, &settings{style: style})
}

type testBindBase struct {
	Region string
}

type testBindParams struct {
	testBindBase
	ID     int64
	Name   string `db:"user_name"`
	Skip   string `db:"-"`
	Status string
	hidden string
}

func TestBindQuery(t *testing.T) {
	type tc struct {
		name   string
		style  PlaceholderStyle
		sql    string
		params any
		want   string
		args   []any
	}
	cases := []tc{
		{"no params", Question, "SELECT 1", nil, "SELECT 1", nil},
		{"single", Question, "SELECT * FROM t WHERE a = :a", map[string]any{"a": 1}, "SELECT * FROM t WHERE a = ?", []any{1}},
		{"repeated name", Question, "a = :a OR b = :a", map[string]any{"a": 7}, "a = ? OR b = ?", []any{7, 7}},
		{"dollar numbering", Dollar, "a = :a AND b = :b AND c = :a", map[string]any{"a": 1, "b": 2}, "a = $1 AND b = $2 AND c = $3", []any{1, 2, 1}},
		{"single quote", Question, "SELECT ':a', 'it''s :b' WHERE x = :x", map[string]any{"x": 1}, "SELECT ':a', 'it''s :b' WHERE x = ?", []any{1}},
		{"double quote and backtick", Question, `SELECT ":a", ` + "`:b`" + ` FROM t WHERE x = :x`, map[string]any{"x": 1}, `SELECT ":a", ` + "`:b`" + ` FROM t WHERE x = ?`, []any{1}},
		{"line comment", Question, "-- :a\nSELECT :b", map[string]any{"b": 1}, "-- :a\nSELECT ?", []any{1}},
		{"block comment", Question, "/* q :a */ SELECT :b", map[string]any{"b": 1}, "/* q :a */ SELECT ?", []any{1}},
		{"unterminated block comment", Question, "SELECT 1 /* :a", nil, "SELECT 1 /* :a", nil},
		{"postgres cast", Dollar, "SELECT :a::int, b::text", map[string]any{"a": 1}, "SELECT $1::int, b::text", []any{1}},
		{"assignment is not a param", Question, "SELECT @v := :a", map[string]any{"a": 1}, "SELECT @v := ?", []any{1}},
		{"time literal", Question, "WHERE t > '10:30' AND x = :x", map[string]any{"x": 1}, "WHERE t > '10:30' AND x = ?", []any{1}},
		{"colon before digit", Question, "SELECT 1:2", nil, "SELECT 1:2", nil},
		{"in list", Question, "id IN (:ids) AND s = :s", map[string]any{"ids": []int64{1, 2, 3}, "s": "x"}, "id IN (?, ?, ?) AND s = ?", []any{int64(1), int64(2), int64(3), "x"}},
		{"in list dollar", Dollar, "s = :s AND id IN (:ids) AND z = :z", map[string]any{"ids": []string{"a", "b"}, "s": 1, "z": 2}, "s = $1 AND id IN ($2, $3) AND z = $4", []any{1, "a", "b", 2}},
		{"byte slice is one value", Question, "d = :d", map[string]any{"d": []byte("ab")}, "d = ?", []any{[]byte("ab")}},
		{"extra params ignored", Question, "a = :a", map[string]any{"a": 1, "zz": 2}, "a = ?", []any{1}},
		{"nil value", Question, "a = :a", map[string]any{"a": nil}, "a = ?", []any{nil}},
		{"struct tags and embedded", Question, "r = :region AND i = :id AND n = :user_name AND s = :STATUS",
			testBindParams{Region: "kr", ID: 5, Name: "kim", Status: "on"}, "r = ? AND i = ? AND n = ? AND s = ?", []any{"kr", int64(5), "kim", "on"}},
		{"struct pointer", Question, "i = :id", &testBindParams{ID: 9}, "i = ?", []any{int64(9)}},
		{"typed map", Question, "a = :a", map[string]string{"a": "x"}, "a = ?", []any{"x"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, args, err := newTestBindDB(c.style).bindQuery(c.sql, c.params)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want || !reflect.DeepEqual(args, c.args) {
				t.Fatalf("got  %q %v\nwant %q %v", got, args, c.want, c.args)
			}
		})
	}
}

func TestBindQueryErrors(t *testing.T) {
	d := newTestBindDB(Question)
	cases := []struct {
		name   string
		sql    string
		params any
		want   error
	}{
		{"missing from map", "a = :a", map[string]any{}, ErrMissingParam},
		{"missing from nil", "a = :a", nil, ErrMissingParam},
		{"missing from struct", "a = :nope", testBindParams{}, ErrMissingParam},
		{"skipped struct field", "a = :skip", testBindParams{}, ErrMissingParam},
		{"unexported struct field", "a = :hidden", testBindParams{}, ErrMissingParam},
		{"empty slice", "a IN (:a)", map[string]any{"a": []int{}}, ErrEmptyInList},
		{"unsupported params", "a = :a", 42, ErrMissingParam},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, _, err := d.bindQuery(c.sql, c.params); !errors.Is(err, c.want) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
		})
	}
}

func TestBindQueryCachesParsedSQL(t *testing.T) {
	d := newTestBindDB(Question)
	for range 3 {
		if _, _, err := d.bindQuery("a = :a", map[string]any{"a": 1}); err != nil {
			t.Fatal(err)
		}
	}
	if n := d.parsed.Len(); n != 1 {
		t.Fatalf("cache len = %d, want 1", n)
	}
}

func TestQueryName(t *testing.T) {
	for in, want := range map[string]string{
		"/* user.search */ SELECT 1": "user.search",
		"SELECT 1 /*  x  */":         "x",
		"SELECT 1":                   "",
		"/* a */ SELECT /* b */ 1":   "a",
		"/* unterminated SELECT 1":   "",
	} {
		if got := queryName(in); got != want {
			t.Errorf("queryName(%q) = %q, want %q", in, got, want)
		}
	}
}
