package dss

import (
	"sync"
	"time"
)

// CacheStore : CacheStore 구조체
// - 각 항목이 유효기간을 갖는 Map 으로 일정 시간 이후에는 조회 불가
// - 항목 등록 시 유효기간을 지정하여 등록
// - 모든 IO는 Mutex 를 이용하여 동기화 처리
type CacheStore[T any] struct {
	storage map[string]*CacheItem[T]
	lock    sync.Mutex
}

// CacheItem : CacheMap 에 등록되는 각 항목의 구조체
type CacheItem[T any] struct {
	Item    *T
	Expires time.Time
}

// NewCacheStore : 새로운 CacheStore 객체 생성
func NewCacheStore[T any]() *CacheStore[T] {
	return &CacheStore[T]{
		storage: map[string]*CacheItem[T]{},
		lock:    sync.Mutex{},
	}
}

// Get : CacheMap 으로 부터 'Key' 기준으로 값 조회
func (v *CacheStore[T]) Get(ke string) *T {
	if len(ke) == 0 {
		return nil
	}

	v.lock.Lock()
	defer v.lock.Unlock()

	item := v.storage[ke]
	if item == nil {
		return nil
	}

	if item.IsExpired() {
		return nil
	}
	return item.Item
}

// Put : CacheMap 에 새로운 항목을 등록, 기존에 Key 가 같은 항목이 있었다면 overwrite 처리됨
func (v *CacheStore[T]) Put(ke string, va *T, ttl time.Duration) {
	if len(ke) == 0 {
		return
	}
	if ttl == 0 {
		return
	}

	v.lock.Lock()
	defer v.lock.Unlock()

	if va == nil {
		delete(v.storage, ke)
	} else {
		v.storage[ke] = &CacheItem[T]{
			Item:    va,
			Expires: time.Now().Add(ttl),
		}
	}
}

// Clear : 특정 항목을 Key 를 기준으로 삭제
func (v *CacheStore[T]) Clear(ke string) {
	if len(ke) == 0 {
		return
	}

	v.lock.Lock()
	defer v.lock.Unlock()

	delete(v.storage, ke)
}

// IsExpired : 특정 항목이 만료되었는지 여부 체크
func (v *CacheItem[T]) IsExpired() bool {
	if v == nil {
		return true
	}
	return v.Expires.Before(time.Now())
}

// ClearAll : Map 에 저장된 모든 항목을 삭제 처리
func (v *CacheStore[T]) ClearAll() {
	v.lock.Lock()
	defer v.lock.Unlock()

	kes := make([]string, 0)

	for ke := range v.storage {
		kes = append(kes, ke)
	}

	for _, ke := range kes {
		delete(v.storage, ke)
	}
}

// Len : Map 에 저장된 항목의 수 조회
func (v *CacheStore[T]) Len() int {
	v.lock.Lock()
	defer v.lock.Unlock()

	return len(v.storage)
}

// GC : 만료된 항목을 실제 삭제 처리
func (v *CacheStore[T]) GC() {
	v.lock.Lock()
	defer v.lock.Unlock()

	kes := make([]string, 0)

	for ke, item := range v.storage {
		if item.IsExpired() {
			kes = append(kes, ke)
		}
	}

	for _, ke := range kes {
		delete(v.storage, ke)
	}
}
