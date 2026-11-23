package utils

import (
	"cmp"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type stringSvc struct{}

var String = stringSvc{}

// Default 는 val 이 빈 문자열이면 defVal 을 반환한다.
func (stringSvc) Default(val, defVal string) string {
	return cmp.Or(val, defVal)
}

func (stringSvc) DefaultWithTrim(val, defVal string) string {
	if strings.TrimSpace(val) == "" {
		return defVal
	}
	return val
}

// Int64ToStr 는 정수를 십진 문자열로 바꾼다.
func (stringSvc) Int64ToStr(val int64) string {
	return strconv.FormatInt(val, 10)
}

// IntToStr 는 정수를 십진 문자열로 바꾼다.
func (stringSvc) IntToStr(val int) string {
	return strconv.Itoa(val)
}

func (stringSvc) Float64ToStr(val float64) string {
	return strconv.FormatFloat(val, 'f', 2, 64)
}

func (stringSvc) Float32ToStr(val float32) string {
	return strconv.FormatFloat(float64(val), 'f', 2, 32)
}

func (stringSvc) Str2Int(str string, defaultVal int) int {
	value, err := strconv.Atoi(strings.TrimSpace(str))
	if err != nil {
		return defaultVal
	}
	return value
}

func (stringSvc) Str2Int64(str string, defaultVal int64) int64 {
	value, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		return defaultVal
	}
	return value
}

// CutFirst 는 str 에서 첫 delim 앞까지를 반환한다. delim 이 없으면 str 전체, delim 이 비어 있거나 맨 앞이면 빈 문자열이다.
func (stringSvc) CutFirst(str string, delim string) string {
	before, _, _ := strings.Cut(str, delim)
	return before
}

// ContainInSlice 는 sl 에 str 이 있는지 확인한다. sl 이나 str 이 비어 있으면 false 이다.
func (stringSvc) ContainInSlice(sl []string, str string) bool {
	if len(sl) > 0 && len(str) > 0 {
		if slices.Contains(sl, str) {
			return true
		}
	}
	return false
}

func (stringSvc) JSON(obj any) string {
	if obj == nil {
		return "{}"
	}

	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		fmt.Printf("json.Marshal fail : %v\n", err)
		return "{}"
	}
	return string(jsonBytes)

}

func (stringSvc) JSONPretty(obj any) string {
	if obj == nil {
		return "{}"
	}

	jsonBytes, err := json.MarshalIndent(obj, "", "   ")
	if err != nil {
		return "{}"
	}

	return string(jsonBytes)
}

func (stringSvc) Empty(str string) bool {
	return strings.TrimSpace(str) == ""
}

// ToString : 임의의 값을 문자열로 변환한다.
//   - nil : ""
//   - float : 소수점 이하 불필요한 0 없이 표기 (3.0 -> "3")
//   - map, slice, array, struct : JSON 문자열
//   - 그 외 : fmt.Sprint
func (stringSvc) ToString(a any) string {
	switch t := a.(type) {
	case nil:
		return ""
	case string:
		return t
	case []byte:
		return string(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32)
	case error, fmt.Stringer:
		return fmt.Sprint(t)
	}

	switch reflect.ValueOf(a).Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
		if b, err := json.Marshal(a); err == nil {
			return string(b)
		}
	}
	return fmt.Sprint(a)
}
