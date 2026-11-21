package logs

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConsoleWriterAndFlag(t *testing.T) {
	var con bytes.Buffer
	l := NewLogger(nil, WithConsoleWriter(&con))
	l.Info("hello")
	if !strings.Contains(con.String(), "hello") {
		t.Fatalf("console output = %q", con.String())
	}

	con.Reset()
	l = NewLogger(nil, WithConsoleWriter(&con), WithConsoleFlag(false))
	l.Info("hidden")
	l.Error("hidden")
	l.api("hidden")
	l.Debug("hidden")
	if con.Len() != 0 {
		t.Fatalf("console flag off but output = %q", con.String())
	}
}

func TestLevelPrefixFlagOnConsole(t *testing.T) {
	var con bytes.Buffer
	l := NewLogger(nil, WithConsoleWriter(&con), WithConsoleTimestampFlag(false))
	l.Info("with-level")
	if !strings.Contains(con.String(), "[INFO] with-level") {
		t.Fatalf("default must show level: %q", con.String())
	}

	con.Reset()
	l = NewLogger(nil, WithConsoleWriter(&con), WithConsoleTimestampFlag(false), WithLevelPrefixFlag(false))
	l.Info("no-level")
	if strings.Contains(con.String(), "[INFO]") || !strings.Contains(con.String(), "no-level") {
		t.Fatalf("level flag off: %q", con.String())
	}

	// WithGroup 으로 만든 로거에도 유지
	con.Reset()
	l.WithGroup("g").Error("grouped")
	if strings.Contains(con.String(), "[ERROR]") {
		t.Fatalf("level flag lost after WithGroup: %q", con.String())
	}
}

func TestConsoleWriterNilKeepsDefault(t *testing.T) {
	l := NewLogger(nil, WithConsoleWriter(nil))
	if l.consoleLogHandler.writer != os.Stdout {
		t.Fatal("nil writer must keep os.Stdout")
	}
}

func TestLevelAppliesToConsoleAndFile(t *testing.T) {
	var con, file bytes.Buffer
	l := NewLogger(&file, WithConsoleWriter(&con), WithLevel(slog.LevelInfo))
	l.Debug("dbg-1")
	l.Info("inf-1")
	if strings.Contains(con.String(), "dbg-1") || strings.Contains(file.String(), "dbg-1") {
		t.Fatalf("debug must be filtered\nconsole=%q\nfile=%q", con.String(), file.String())
	}
	if !strings.Contains(con.String(), "inf-1") || !strings.Contains(file.String(), "inf-1") {
		t.Fatalf("info must pass\nconsole=%q\nfile=%q", con.String(), file.String())
	}

	// 실행 중 변경, WithGroup 으로 만든 로거에도 적용
	g := l.WithGroup("g")
	l.SetLevel(slog.LevelDebug)
	g.Debug("dbg-2")
	if !strings.Contains(con.String(), "dbg-2") || !strings.Contains(file.String(), "dbg-2") {
		t.Fatalf("SetLevel must reach grouped logger\nconsole=%q\nfile=%q", con.String(), file.String())
	}
}

func TestAPILogIgnoresLevel(t *testing.T) {
	var con, file bytes.Buffer
	l := NewLogger(&file, WithConsoleWriter(&con), WithLevel(slog.LevelError))

	l.Info("info-dropped")
	l.api("api-1", "path", "/x")
	if strings.Contains(con.String()+file.String(), "info-dropped") {
		t.Fatal("Info must be filtered by WithLevel(Error)")
	}
	if !strings.Contains(con.String(), "api-1") || !strings.Contains(file.String(), "api-1") {
		t.Fatalf("API must ignore WithLevel\nconsole=%q\nfile=%q", con.String(), file.String())
	}
	if !strings.Contains(con.String(), "[API ] api-1") {
		t.Fatalf("console must show [API ]: %q", con.String())
	}
	if strings.Contains(file.String(), `"level"`) {
		t.Fatalf("file must not have level field for API: %q", file.String())
	}
	if !strings.Contains(file.String(), `"path":"/x"`) {
		t.Fatalf("API attrs missing: %q", file.String())
	}

	// SetLevel, WithGroup, 콘솔 끄기와의 조합
	con.Reset()
	file.Reset()
	g := NewLogger(&file, WithConsoleWriter(&con), WithConsoleFlag(false), WithLevel(slog.LevelError)).WithGroup("g")
	g.api("api-2")
	if con.Len() != 0 || !strings.Contains(file.String(), "api-2") {
		t.Fatalf("console off: file only\nconsole=%q\nfile=%q", con.String(), file.String())
	}
}

func TestAPILogLevelPrefixOptions(t *testing.T) {
	var con, file bytes.Buffer
	l := NewLogger(&file, WithConsoleWriter(&con), WithConsoleTimestampFlag(false), WithLevelPrefixFlag(false))
	l.api("api-x")
	if strings.Contains(con.String(), "API ]") || !strings.Contains(con.String(), "api-x") {
		t.Fatalf("level prefix flag off hides [API ]: %q", con.String())
	}

	// 다른 레벨의 파일 로그는 level 필드를 유지한다
	file.Reset()
	l.Info("plain")
	l.Error("boom")
	if !strings.Contains(file.String(), `"level":"INFO"`) || !strings.Contains(file.String(), `"level":"ERROR"`) {
		t.Fatalf("non-API logs must keep level: %q", file.String())
	}
}

func TestFileHandlerKeepsUserReplaceAttr(t *testing.T) {
	var buf bytes.Buffer
	h := NewFileLogHandler(&buf, &slog.HandlerOptions{
		ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
			if a.Key == slog.MessageKey {
				return slog.String(slog.MessageKey, "replaced")
			}
			return a
		},
	})
	slog.New(h).Info("orig")
	if !strings.Contains(buf.String(), "replaced") {
		t.Fatalf("user ReplaceAttr lost: %q", buf.String())
	}
}

func TestFileMaskKeepsAfterWithGroup(t *testing.T) {
	var file bytes.Buffer
	l := NewLogger(&file, WithConsoleFlag(false)).WithGroup("g")
	l.Info("m", "password", "pw-1234")
	if strings.Contains(file.String(), "pw-1234") {
		t.Fatalf("mask lost after WithGroup: %s", file.String())
	}
}

func TestInitSetDefaultAndClose(t *testing.T) {
	t.Cleanup(func() { SetDefault(nil) })

	var con bytes.Buffer
	Init(nil, WithConsoleWriter(&con))
	Info("via-default")
	if !strings.Contains(con.String(), "via-default") {
		t.Fatalf("console = %q", con.String())
	}
	if Default() == nil {
		t.Fatal("Default() is nil after Init")
	}

	SetDefault(nil)
	con.Reset()
	Info("nothing")
	Debug("nothing")
	Error("nothing")
	API("nothing")
	if con.Len() != 0 {
		t.Fatalf("nil default must be silent, got %q", con.String())
	}

	if err := Close(); err != nil { // 기본 로거가 없어도 안전
		t.Fatal(err)
	}
}

func TestInitForDevKeepsBehaviour(t *testing.T) {
	t.Cleanup(func() { SetDefault(nil) })
	InitForDev(nil)
	l := Default()
	if l == nil || !l.consoleFlag {
		t.Fatal("InitForDev must keep console on")
	}
	var con bytes.Buffer
	l.consoleLogHandler.writer = &con // 테스트 출력 캡처
	Info("m", "phone_num", "01012345678")
	if strings.Contains(con.String(), "01012345678") || !strings.Contains(con.String(), "***") {
		t.Fatalf("phone_num must be masked on console: %q", con.String())
	}
}

func TestOpenFileNameAndAppend(t *testing.T) {
	old := now
	now = func() time.Time { return time.Date(2026, 11, 6, 9, 0, 0, 0, time.Local) }
	t.Cleanup(func() { now = old })

	dir := filepath.Join(t.TempDir(), "a", "b") // 없는 디렉토리도 생성
	w, err := OpenFile(dir, "picorgan")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "picorgan-20261106.log"); w.Path() != want {
		t.Fatalf("path = %q, want %q", w.Path(), want)
	}
	w.Write([]byte("one\n"))
	w.Close()

	w2, err := OpenFile(dir, "picorgan") // 같은 날 다시 열면 이어쓰기
	if err != nil {
		t.Fatal(err)
	}
	w2.Write([]byte("two\n"))
	w2.Close()

	b, _ := os.ReadFile(w.Path())
	if string(b) != "one\ntwo\n" {
		t.Fatalf("content = %q", b)
	}

	w3, err := OpenFile(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	defer w3.Close()
	if filepath.Base(w3.Path()) != "app-20261106.log" {
		t.Fatalf("default prefix: %q", w3.Path())
	}
}

func TestOpenFileDefaultBasePath(t *testing.T) {
	old := now
	now = func() time.Time { return time.Date(2026, 11, 6, 9, 0, 0, 0, time.Local) }
	t.Cleanup(func() { now = old })

	dir := t.TempDir()
	t.Chdir(dir) // 기본 경로는 실행하는 현재 위치 기준

	w, err := OpenFile("", "x")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if DefaultBasePath != "./logs" {
		t.Fatalf("DefaultBasePath = %q", DefaultBasePath)
	}
	if _, err := os.Stat(filepath.Join(dir, "logs", "x-20261106.log")); err != nil {
		t.Fatalf("default log file not created under ./logs: %v", err)
	}
}

func TestFileWriterClose(t *testing.T) {
	w, err := OpenFile(t.TempDir(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil { // 중복 Close 는 안전
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("x")); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("write after close: %v", err)
	}
}

func TestCloseClosesOnlyFileWriter(t *testing.T) {
	t.Cleanup(func() { SetDefault(nil) })

	w, err := OpenFile(t.TempDir(), "x")
	if err != nil {
		t.Fatal(err)
	}
	Init(w, WithConsoleFlag(false))
	Info("before close")
	if err := Close(); err != nil {
		t.Fatal(err)
	}
	if Default() != nil {
		t.Fatal("Close must clear default logger")
	}
	if _, err := w.Write([]byte("x")); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("file writer must be closed: %v", err)
	}
	Info("after close") // 패닉 없이 무시

	// FileWriter 가 아닌 writer 는 닫지 않는다
	var buf bytes.Buffer
	l := NewLogger(&buf, WithConsoleFlag(false))
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l.Info("still works")
	if !strings.Contains(buf.String(), "still works") {
		t.Fatal("non-FileWriter output must stay usable")
	}
}

func TestDefaultLoggerConcurrent(t *testing.T) {
	t.Cleanup(func() { SetDefault(nil) })
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 200 {
				Init(nil, WithConsoleWriter(&bytes.Buffer{}))
				_ = Close()
			}
		}()
		go func() {
			defer wg.Done()
			for range 200 {
				Info("x")
				Debug("x")
			}
		}()
	}
	wg.Wait()
}
