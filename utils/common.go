package utils

import "uuid"

// NewUUID 는 새 UUID 를 문자열로 반환한다. 표준 uuid 패키지의 New 를 사용한다(현재 v4).
func NewUUID() string {
	return uuid.New().String()
}

// IfThenElse 는 cond 가 참이면 aVal, 아니면 bVal 을 반환한다. 다른 언어의 (cond) ? a : b 에 해당한다.
//
// 함수 호출이므로 aVal 과 bVal 이 모두 먼저 계산된다. 선택되지 않는 쪽에서 panic 이 나거나(nil 역참조 등)
// 비용이 큰 계산이 있으면 if 문을 쓴다.
func IfThenElse[V any](cond bool, aVal, bVal V) V {
	if cond {
		return aVal
	}
	return bVal
}
