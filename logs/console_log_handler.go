package logs

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gtcheols/rcnd-common/utils"
)

type ConsoleLogHandler struct {
	mu              *sync.Mutex
	writer          io.Writer
	opts            slog.HandlerOptions
	attrs           []slog.Attr
	group           string
	timestampFlag   bool
	levelPrefixFlag bool
	maskCols        []string
}

func NewConsoleLogHandler(out io.Writer, opts *slog.HandlerOptions) *ConsoleLogHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}

	return &ConsoleLogHandler{
		mu:              &sync.Mutex{},
		writer:          out,
		opts:            *opts,
		timestampFlag:   defaultConsoleTimestampFlag,
		levelPrefixFlag: defaultLevelPrefixFlag,
	}
}

func (h *ConsoleLogHandler) Enabled(_ context.Context, level slog.Level) bool {
	minLevel := slog.LevelInfo
	if h.opts.Level != nil {
		minLevel = h.opts.Level.Level()
	}
	return level >= minLevel
}

func (h *ConsoleLogHandler) Handle(ctx context.Context, r slog.Record) error {
	// 컨텍스트의 request_id 와 속성 (컨텍스트 없는 호출은 비어 있어 이전과 같은 출력)
	requestID, ctxAttrList := ctxAttrs(ctx)

	h.mu.Lock()
	defer h.mu.Unlock()

	// 시간 및 레벨 포맷
	timeStr := r.Time.Format(time.DateTime)
	levelStr := r.Level.String()
	if r.Level == LevelAPI {
		levelStr = "API " // [API ] 로 고정
	}

	// 기본 텍스트 포맷 구성 [2026-09-07 15:04:06] [INFO] 메시지
	var sb strings.Builder
	if h.timestampFlag {
		fmt.Fprintf(&sb, "[%s] ", timeStr)
	}
	if h.levelPrefixFlag {
		fmt.Fprintf(&sb, "[%s] ", levelStr)
	}
	if requestID != "" {
		fmt.Fprintf(&sb, "[%s] ", requestID) // [ts] [LEVEL] [request_id] 메시지
	}
	fmt.Fprintf(&sb, "%s", r.Message)

	// 컨텍스트 속성을 먼저, 호출 시 넘긴 속성을 그 뒤에 출력한다. (파일 로그와 같은 순서)
	for _, a := range ctxAttrList {
		h.writeAttr(&sb, a)
	}
	// 기존 저장된 속성(Attrs) 및 Record 속성 순회 출력
	r.Attrs(func(a slog.Attr) bool {
		h.writeAttr(&sb, a)
		return true
	})

	for _, attr := range h.attrs {
		fmt.Fprintf(&sb, " %s=%v", attr.Key, attr.Value.Any())
	}

	_, err := fmt.Fprintln(h.writer, sb.String())
	return err
}

// writeAttr 는 속성 하나를 " key=value" 로 쓴다. 마스킹 대상 키는 값을 ***로 바꾼다. (호출 속성과 컨텍스트 속성에 같은 규칙)
func (h *ConsoleLogHandler) writeAttr(sb *strings.Builder, a slog.Attr) {
	if len(h.maskCols) > 0 && utils.String.ContainInSlice(h.maskCols, maskKeyName(a.Key)) {
		fmt.Fprintf(sb, " %s=%v", a.Key, "***")
		return
	}
	fmt.Fprintf(sb, " %s=%v", a.Key, a.Value.Any())
}

func (h *ConsoleLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h2 := *h
	h2.attrs = append(append([]slog.Attr(nil), h.attrs...), attrs...)
	return &h2
}

func (h *ConsoleLogHandler) WithGroup(name string) slog.Handler {
	h2 := *h
	h2.group = name
	return &h2
}
