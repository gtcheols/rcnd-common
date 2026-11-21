package logs

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"rcnd-proj.com/rcnd-common/utils"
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

func (h *ConsoleLogHandler) Handle(_ context.Context, r slog.Record) error {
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
	fmt.Fprintf(&sb, "%s", r.Message)

	// 기존 저장된 속성(Attrs) 및 Record 속성 순회 출력
	r.Attrs(func(a slog.Attr) bool {
		var maskFlag = false
		if len(h.maskCols) > 0 {
			if utils.String.ContainInSlice(h.maskCols, a.Key) {
				maskFlag = true
			}
		}

		if maskFlag {
			fmt.Fprintf(&sb, " %s=%v", a.Key, "***")
		} else {
			fmt.Fprintf(&sb, " %s=%v", a.Key, a.Value.Any())
		}

		return true
	})

	for _, attr := range h.attrs {
		fmt.Fprintf(&sb, " %s=%v", attr.Key, attr.Value.Any())
	}

	_, err := fmt.Fprintln(h.writer, sb.String())
	return err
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
