package logs

import (
	"context"
	"io"
	"log/slog"
	"regexp"
	"strings"
)

type FileLogHandler struct {
	next          slog.Handler
	maskCols      []string
	timestampFlag bool
	out           io.Writer
	opts          slog.HandlerOptions
	replaceAttr   func(groups []string, a slog.Attr) slog.Attr // 필드 변환 (WithReplaceAttr)
}

func NewFileLogHandler(out io.Writer, opts *slog.HandlerOptions) *FileLogHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	h := &FileLogHandler{
		maskCols:      []string{},
		timestampFlag: defaultTimestampFlag,
		out:           out,
		opts:          *opts,
	}
	h.initNext()
	return h
}

// initNext 는 JSON 출력 핸들러를 만든다. 필드 변환 옵션(WithReplaceAttr)이 정해진 뒤(NewLogger 의 옵션 적용 후)
// 다시 호출해 반영한다.
func (h *FileLogHandler) initNext() {
	o := h.opts
	userReplace := h.replaceAttr
	if userReplace == nil {
		userReplace = o.ReplaceAttr
	}
	o.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
		// API 로그는 별도 용도의 로그이므로 level 필드를 기록하지 않는다. (다른 레벨은 그대로)
		if len(groups) == 0 && a.Key == slog.LevelKey {
			if lv, ok := a.Value.Any().(slog.Level); ok && lv == LevelAPI {
				return slog.Attr{}
			}
		}
		if userReplace != nil {
			return userReplace(groups, a)
		}
		return a
	}
	h.next = slog.NewJSONHandler(h.out, &o)
}

func (h *FileLogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *FileLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h2 := *h
	h2.next = h.next.WithAttrs(attrs)
	return &h2
}

func (h *FileLogHandler) WithGroup(name string) slog.Handler {
	h2 := *h
	h2.next = h.next.WithGroup(name)
	return &h2
}

func (h *FileLogHandler) Handle(ctx context.Context, r slog.Record) error {
	out := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)

	// 컨텍스트의 request_id 를 첫 속성으로, 컨텍스트 속성을 호출 시 넘긴 속성보다 앞에 둔다.
	// 컨텍스트 속성에도 호출 속성과 같은 마스킹을 적용한다.
	requestID, ctxAttrList := ctxAttrs(ctx)
	if requestID != "" {
		out.AddAttrs(slog.String("request_id", requestID))
	}
	for _, a := range ctxAttrList {
		out.AddAttrs(maskAttr(a))
	}

	r.Attrs(func(a slog.Attr) bool {
		out.AddAttrs(maskAttr(a)) // 변조
		return true
	})
	return h.next.Handle(ctx, out)
}

func maskAttr(a slog.Attr) slog.Attr {
	switch strings.ToLower(maskKeyName(a.Key)) {
	case "email":
		return slog.String(a.Key, maskEmail(a.Value.String()))
	case "token", "password", "secret":
		return slog.String(a.Key, "***")
	case "note":
		return slog.String(a.Key, maskInline(a.Value.String()))
	default:
		return a
	}
}

func maskEmail(s string) string {
	at := strings.IndexByte(s, '@')
	if at <= 1 {
		return "***"
	}
	return s[:1] + "***" + s[at:]
}

var (
	reEmail = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	reToken = regexp.MustCompile(`(?i)\btoken=([A-Za-z0-9._\-]+)\b`)
)

func maskInline(s string) string {
	s = reEmail.ReplaceAllStringFunc(s, maskEmail) // email pattern
	s = reToken.ReplaceAllString(s, "token=***")   // token pattern
	return s
}

// maskKeyName 은 마스킹 규칙을 적용할 때 비교하는 키 이름이다. "param.password" 처럼 점으로 구분한 키는 마지막 이름("password")으로 판단한다.
func maskKeyName(key string) string {
	if i := strings.LastIndexByte(key, '.'); i >= 0 {
		return key[i+1:]
	}
	return key
}
