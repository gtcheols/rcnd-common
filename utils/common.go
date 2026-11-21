package utils

import (
	"github.com/google/uuid"
)

func NewUUID() string {
	// TODO: golang 1.27 부터 표준 라이브러리로 UUID 생성 가능
	id := uuid.New().String()
	return id
}

func IfThenElse[V any](cond bool, aVal, bVal V) V {
	if cond {
		return aVal
	}
	return bVal
}
