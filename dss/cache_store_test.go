package dss_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/gtcheols/rcnd-common/dss"
)

func TestCacheStore_Get(t *testing.T) {
	type args struct {
		ke string
	}
	tests := []struct {
		name string
		v    *dss.CacheStore[int]
		args args
		want *int
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &dss.CacheStore[int]{}
			if got := v.Get(tt.args.ke); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CacheStore[T].Get() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCacheStore_Put(t *testing.T) {
	type args struct {
		ke  string
		va  *int
		ttl time.Duration
	}
	tests := []struct {
		name string
		v    *dss.CacheStore[int]
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &dss.CacheStore[int]{}
			v.Put(tt.args.ke, tt.args.va, tt.args.ttl)
		})
	}
}

func TestCacheStore_Clear(t *testing.T) {
	type args struct {
		ke string
	}
	tests := []struct {
		name string
		v    *dss.CacheStore[int]
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &dss.CacheStore[int]{}
			v.Clear(tt.args.ke)
		})
	}
}

func TestCacheItem_IsExpired(t *testing.T) {
	tests := []struct {
		name string
		v    *dss.CacheItem[int]
		want bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &dss.CacheItem[int]{}
			if got := v.IsExpired(); got != tt.want {
				t.Errorf("CacheItem[T].IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCacheStore_ClearAll(t *testing.T) {
	tests := []struct {
		name string
		v    *dss.CacheStore[int]
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &dss.CacheStore[int]{}
			v.ClearAll()
		})
	}
}

func TestCacheStore_Len(t *testing.T) {
	tests := []struct {
		name string
		v    *dss.CacheStore[int]
		want int
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &dss.CacheStore[int]{}
			if got := v.Len(); got != tt.want {
				t.Errorf("CacheStore[T].Len() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCacheStore_GC(t *testing.T) {
	tests := []struct {
		name string
		v    *dss.CacheStore[int]
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &dss.CacheStore[int]{}
			v.GC()
		})
	}
}
