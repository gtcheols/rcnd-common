package logs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync/atomic"
)

// defaultLogger 는 패키지 수준 함수(Debug, Info 등)가 쓰는 로거이다.
// Finalizer(시그널 처리 goroutine)에서 호출될 수 있으므로 atomic 으로 보관한다.
var defaultLogger atomic.Pointer[Logger]

// defaultAPILogger 는 패키지 함수 API 가 쓰는 API 전용 로거이다. 없으면 defaultLogger 를 쓴다.
var defaultAPILogger atomic.Pointer[APILogger]

// Init 은 기본 로거를 만든다. fileOut 이 nil 이면 파일 출력은 하지 않는다.
// 앱 설정(console_log, log_base_path, log_prefix, verbose)으로 초기화하려면 apps.InitLogger 를 쓴다.
// 콘솔 끄기, 콘솔 출력 대상, 레벨 등은 LoggerOption 으로 지정한다.
//
//	logs.Init(w, logs.WithConsoleFlag(false), logs.WithLevel(slog.LevelDebug))
func Init(fileOut io.Writer, opts ...LoggerOption) {
	SetDefault(NewLogger(fileOut, opts...))
}

// InitForDev 는 개발용 기본 설정(콘솔 + 선택적 파일, phone_num 마스킹)으로 기본 로거를 만든다.
func InitForDev(logWriter io.Writer) {
	Init(logWriter, WithMaskCols([]string{"phone_num"}))
}

// SetDefault 는 직접 만든 로거를 기본 로거로 지정한다. nil 이면 로깅을 끈다.
func SetDefault(l *Logger) {
	defaultLogger.Store(l)
}

// Default 는 현재 기본 로거를 돌려준다. 지정되지 않았으면 nil.
func Default() *Logger {
	return defaultLogger.Load()
}

// InitAPI 는 기본 API 로거를 만든다. (NewAPILogger 와 같은 설정)
// 설정하면 패키지 함수 API 는 이 로거로 기록하고, 설정하지 않으면 기본 로거(Init)로 기록한다.
func InitAPI(fileOut io.Writer, opts ...LoggerOption) {
	SetDefaultAPI(NewAPILogger(fileOut, opts...))
}

// SetDefaultAPI 는 직접 만든 API 로거를 기본 API 로거로 지정한다. nil 이면 해제하여 기본 로거로 되돌린다.
func SetDefaultAPI(a *APILogger) {
	defaultAPILogger.Store(a)
}

// DefaultAPI 는 현재 기본 API 로거를 돌려준다. 지정되지 않았으면 nil.
func DefaultAPI() *APILogger {
	return defaultAPILogger.Load()
}

// Close 는 기본 로거와 기본 API 로거가 쓰던 파일(OpenFile 로 연 FileWriter)을 닫고 둘 다 해제한다.
// 이후의 Debug, Info, API 등은 아무것도 하지 않는다. 여러 번 호출해도 안전하다.
func Close() error {
	var errs []error
	if a := defaultAPILogger.Swap(nil); a != nil {
		errs = append(errs, a.Close())
	}
	if l := defaultLogger.Swap(nil); l != nil {
		errs = append(errs, l.Close())
	}
	return errors.Join(errs...)
}

// Debug, Info, Warn, Error 는 기본 로거로 컨텍스트 없이 기록한다. 기본 로거가 없으면 아무것도 하지 않는다.
func Debug(fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.Debug(fm, a...)
	}
}

func Info(fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.Info(fm, a...)
	}
}

func Warn(fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.Warn(fm, a...)
	}
}

func Error(fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.Error(fm, a...)
	}
}

// DebugContext, InfoContext, WarnContext, ErrorContext 는 기본 로거로 ctx 의 request_id 와 속성을 붙여 기록한다.
// 기본 로거가 없으면 아무것도 하지 않는다.
//
//	logs.InfoContext(ctx, "photo applied", logs.Any("count", n))
func DebugContext(ctx context.Context, fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.DebugContext(ctx, fm, a...)
	}
}

func InfoContext(ctx context.Context, fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.InfoContext(ctx, fm, a...)
	}
}

func WarnContext(ctx context.Context, fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.WarnContext(ctx, fm, a...)
	}
}

func ErrorContext(ctx context.Context, fm string, a ...any) {
	if l := defaultLogger.Load(); l != nil {
		l.ErrorContext(ctx, fm, a...)
	}
}

// API 는 API 로그를 기록한다. 기본 API 로거가 있으면 그쪽으로, 없으면 기본 로거로 기록한다.
// (레벨은 LevelAPI 고정이며 WithLevel 의 영향을 받지 않는다)
func API(fm string, a ...any) {
	if al := defaultAPILogger.Load(); al != nil {
		al.Log(fm, a...)
		return
	}
	if l := defaultLogger.Load(); l != nil {
		l.api(fm, a...)
	}
}

func StdErr(fm string, a ...any) {
	fmt.Fprintf(os.Stderr, fmt.Sprintf("%s\n", fm), a...)
}

// Enabled 는 기본 로거에서 level 의 로그가 기록되는지 알려 준다. 기본 로거가 없으면 false 이다.
func Enabled(level slog.Level) bool {
	if l := Default(); l != nil {
		return l.Enabled(level)
	}
	return false
}
