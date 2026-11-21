package logs

import "io"

// APILogger 는 서버의 인터페이스(API 호출) 로그 전용 로거이다. 다른 로그와 섞이지 않도록 보통 별도 파일에 기록한다.
//
// NewAPILogger 가 정하는 설정 :
//   - 레벨은 LevelAPI 로 고정이며 WithLevel/SetLevel 의 영향을 받지 않는다. (항상 기록)
//   - 파일(JSON)에는 level 필드가 없다.
//   - 콘솔 출력은 기본으로 끈다. 켜면(WithConsoleFlag(true)) `[API ]` 로 표시한다.
//
// API 로거를 여러 개 만들어 쓸 수 있다. 값이 nil 인 *APILogger 에 Log, Close 를 호출해도 안전하다.
type APILogger struct {
	l *Logger
}

// NewAPILogger 는 API 로그 전용 로거를 만든다. fileOut 이 nil 이면 파일 출력은 하지 않는다.
// opts 는 기본 설정(콘솔 끔) 뒤에 적용되므로 WithConsoleFlag(true), WithConsoleWriter, WithMaskCols,
// WithTimestampFlag, WithConsoleTimestampFlag, WithLevelPrefixFlag 등을 쓸 수 있다.
func NewAPILogger(fileOut io.Writer, opts ...LoggerOption) *APILogger {
	all := append([]LoggerOption{WithConsoleFlag(false)}, opts...)
	return &APILogger{l: NewLogger(fileOut, all...)}
}

// Log 는 API 로그 한 건을 기록한다. fm 은 메시지, a 는 key, value 쌍(또는 slog.Attr)이다.
func (a *APILogger) Log(fm string, args ...any) {
	if a == nil {
		return
	}
	a.l.api(fm, args...)
}

// Close 는 파일 출력이 OpenFile 로 연 *FileWriter 이면 닫는다. 다른 io.Writer 는 닫지 않는다.
func (a *APILogger) Close() error {
	if a == nil {
		return nil
	}
	return a.l.Close()
}
