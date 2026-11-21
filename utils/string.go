package utils

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type stringSvc struct{}

var String = stringSvc{}

func (stringSvc) Default(val, defVal string) string {
	if len(val) == 0 {
		return defVal
	}
	return val
}

func (stringSvc) DefaultWithTrim(val, defVal string) string {
	if strings.TrimSpace(val) == "" {
		return defVal
	}
	return val
}

func (stringSvc) Int64ToStr(val int64) string {
	return strconv.Itoa(int(val))
}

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

func (stringSvc) CutFirst(str string, delim string) string {
	if len(delim) == 0 {
		return ""
	}

	var idxOfDel = strings.Index(str, delim)
	if idxOfDel == 0 {
		// If the first character is a delimitor, it returns an empty string.
		return ""
	} else if idxOfDel < 0 {
		// Returns the extire string if no delimitor is found.
		return str
	}

	return str[:idxOfDel]
}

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
