package dss

import (
	"container/list"
	"sync"
)

// LRUCacheStore : LRUCacheStore 구조체
// - 항목 수가 고정된 상한(capacity)을 넘으면 가장 오래 사용하지 않은 항목부터 제거
// - Get, Put 으로 접근한 항목은 가장 최근에 사용한 항목이 됨 (Contains 는 순서를 바꾸지 않음)
// - 유효기간(TTL) 이 아니라 항목 수 기준이므로 메모리 상한이 필요한 곳에 사용 (유효기간 기준은 CacheStore)
// - 모든 IO는 Mutex 를 이용하여 동기화 처리
type LRUCacheStore[T any] struct {
	capacity int
	storage  map[string]*list.Element
	order    *list.List // 앞쪽이 가장 최근에 사용한 항목
	lock     sync.Mutex
}

// lruEntry : 순서 목록에 저장되는 항목
type lruEntry[T any] struct {
	key string
	val T
}

// NewLRUCacheStore : 새로운 LRUCacheStore 객체 생성, capacity 가 1 미만이면 아무 항목도 저장하지 않음
func NewLRUCacheStore[T any](capacity int) *LRUCacheStore[T] {
	return &LRUCacheStore[T]{
		capacity: capacity,
		storage:  map[string]*list.Element{},
		order:    list.New(),
	}
}

// Get : 'Key' 기준으로 값 조회, 조회된 항목은 가장 최근에 사용한 항목이 됨
func (v *LRUCacheStore[T]) Get(ke string) (T, bool) {
	var zero T
	if len(ke) == 0 {
		return zero, false
	}

	v.lock.Lock()
	defer v.lock.Unlock()

	el, ok := v.storage[ke]
	if !ok {
		return zero, false
	}
	v.order.MoveToFront(el)
	return el.Value.(*lruEntry[T]).val, true
}

// Put : 새로운 항목을 등록, 기존에 Key 가 같은 항목이 있었다면 overwrite 처리됨
// - 등록한 항목은 가장 최근에 사용한 항목이 되며, 상한을 넘으면 가장 오래 사용하지 않은 항목을 제거
func (v *LRUCacheStore[T]) Put(ke string, va T) {
	if len(ke) == 0 || v.capacity < 1 {
		return
	}

	v.lock.Lock()
	defer v.lock.Unlock()

	if el, ok := v.storage[ke]; ok {
		el.Value.(*lruEntry[T]).val = va
		v.order.MoveToFront(el)
		return
	}

	v.storage[ke] = v.order.PushFront(&lruEntry[T]{key: ke, val: va})

	for v.order.Len() > v.capacity {
		oldest := v.order.Back()
		v.order.Remove(oldest)
		delete(v.storage, oldest.Value.(*lruEntry[T]).key)
	}
}

// Contains : 항목의 존재 여부 조회, 사용 순서는 바꾸지 않음
func (v *LRUCacheStore[T]) Contains(ke string) bool {
	v.lock.Lock()
	defer v.lock.Unlock()

	_, ok := v.storage[ke]
	return ok
}

// Clear : 특정 항목을 Key 를 기준으로 삭제
func (v *LRUCacheStore[T]) Clear(ke string) {
	if len(ke) == 0 {
		return
	}

	v.lock.Lock()
	defer v.lock.Unlock()

	if el, ok := v.storage[ke]; ok {
		v.order.Remove(el)
		delete(v.storage, ke)
	}
}

// ClearAll : 저장된 모든 항목을 삭제 처리
func (v *LRUCacheStore[T]) ClearAll() {
	v.lock.Lock()
	defer v.lock.Unlock()

	v.storage = map[string]*list.Element{}
	v.order.Init()
}

// Len : 저장된 항목의 수 조회
func (v *LRUCacheStore[T]) Len() int {
	v.lock.Lock()
	defer v.lock.Unlock()

	return v.order.Len()
}

// Cap : 저장할 수 있는 항목 수의 상한 조회
func (v *LRUCacheStore[T]) Cap() int {
	return v.capacity
}
