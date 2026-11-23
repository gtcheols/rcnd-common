package utils

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// ToInt64 는 임의의 값을 int64 로 변환하고 성공 여부를 반환한다. 실패하면 (0, false) 이다.
//
// 변환 규칙은 다음과 같다.
//   - 부호 있는 정수와 부호 없는 정수: 값이 int64 범위 안일 때만 성공한다(uint64 가 MaxInt64 를 넘으면 실패).
//   - float32, float64: 소수부를 절삭한다. NaN, 무한대, int64 범위를 벗어난 값은 실패한다.
//   - json.Number, string: 앞뒤 공백을 지운 뒤 정수로 해석하고, 안 되면 실수로 해석해 소수부를 절삭한다.
//   - 그 외 타입(nil, bool 포함): 실패한다.
func ToInt64(a any) (int64, bool) {
	switch t := a.(type) {
	case int:
		return int64(t), true
	case int8:
		return int64(t), true
	case int16:
		return int64(t), true
	case int32:
		return int64(t), true
	case int64:
		return t, true
	case uint:
		return uint64ToInt64(uint64(t))
	case uint8:
		return int64(t), true
	case uint16:
		return int64(t), true
	case uint32:
		return int64(t), true
	case uint64:
		return uint64ToInt64(t)
	case float32:
		return floatToInt64(float64(t))
	case float64:
		return floatToInt64(t)
	case json.Number:
		return ToInt64(string(t))
	case string:
		str := strings.TrimSpace(t)
		if i, err := strconv.ParseInt(str, 10, 64); err == nil {
			return i, true
		}
		if f, err := strconv.ParseFloat(str, 64); err == nil {
			return floatToInt64(f)
		}
	}
	return 0, false
}

// ToBool 은 bool 과 문자열을 bool 로 변환하고 성공 여부를 반환한다. 실패하면 (false, false) 이다.
//
// 문자열은 앞뒤 공백을 지우고 대소문자를 구분하지 않으며 TRUE, Y 는 true, FALSE, N 은 false 로 해석한다.
// 그 외 타입과 해석할 수 없는 문자열은 실패한다(숫자 0, 1 은 변환하지 않는다).
func ToBool(a any) (bool, bool) {
	switch t := a.(type) {
	case bool:
		return t, true
	case string:
		switch strings.ToUpper(strings.TrimSpace(t)) {
		case "TRUE", "Y":
			return true, true
		case "FALSE", "N":
			return false, true
		}
	}
	return false, false
}

func uint64ToInt64(u uint64) (int64, bool) {
	if u > math.MaxInt64 {
		return 0, false
	}
	return int64(u), true
}

func floatToInt64(f float64) (int64, bool) {
	// float64(math.MaxInt64) == 2^63 이므로 >= 로 비교
	if math.IsNaN(f) || math.IsInf(f, 0) || f >= math.MaxInt64 || f < math.MinInt64 {
		return 0, false
	}
	return int64(f), true
}
