package logs

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// now 는 파일 이름에 쓰는 현재 시각이다. (테스트에서 교체)
var now = time.Now

// DefaultBasePath 는 로그 파일을 두는 기본 디렉토리이다. (실행하는 현재 위치 아래의 logs)
// OpenFile 의 basePath 가 비었을 때 쓰며, apps 의 --logBasePath 기본값도 이 값이다.
const DefaultBasePath = "./logs"

// DefaultFilePrefix 는 OpenFile 의 prefix 가 비었을 때 쓰는 파일 이름 접두어이다.
const DefaultFilePrefix = "app"

// FileWriter 는 로그 파일 출력용 io.WriteCloser 이다. OpenFile 로 만든다.
// 여러 goroutine 에서 Write 해도 안전하며, Close 이후의 Write 는 os.ErrClosed 를 돌려준다.
type FileWriter struct {
	mu     sync.Mutex
	f      *os.File
	path   string
	closed bool
}

// OpenFile 은 basePath 디렉토리(없으면 생성)에 `<prefix>-YYYYMMDD.log` 파일을 이어쓰기로 연다.
// basePath 가 비면 DefaultBasePath(./logs), prefix 가 비면 DefaultFilePrefix 를 쓴다. 파일은 열린 날짜 기준 하나만 쓰고 자동으로 나누지 않는다.
func OpenFile(basePath, prefix string) (*FileWriter, error) {
	if basePath == "" {
		basePath = DefaultBasePath
	}
	if prefix == "" {
		prefix = DefaultFilePrefix
	}
	if err := os.MkdirAll(basePath, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(basePath, fmt.Sprintf("%s-%s.log", prefix, now().Format("20060102")))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &FileWriter{f: f, path: path}, nil
}

// Path 는 로그 파일 경로이다.
func (w *FileWriter) Path() string { return w.path }

func (w *FileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, os.ErrClosed
	}
	return w.f.Write(p)
}

// Close 는 파일을 닫는다. 여러 번 호출해도 안전하다.
func (w *FileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	return w.f.Close()
}
