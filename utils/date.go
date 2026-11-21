package utils

import (
	"time"
)

type dateSvc struct{}

const (
	TimestampFm = string("20060102150405")
	DateFm      = string("20260102")
	DateHourFm  = string("2006010215")
)

var Date = &dateSvc{}

func (v *dateSvc) GetTimestamp() string {
	t := time.Now()
	return t.Format(TimestampFm)
}

func (v *dateSvc) FormatTimestamp(t time.Time) string {
	return t.Format(TimestampFm)
}

func (v *dateSvc) FormatAs(t time.Time, fm string) string {
	return t.Format(fm)
}
