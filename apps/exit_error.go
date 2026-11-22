package apps

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
)

// 종료 코드 : CreateAndRun 이 반환하는 값. 호출자는 이 값으로 os.Exit 하면 된다.
const (
	ExitCodeOK      = 0   // 정상 종료
	ExitCodeFail    = 1   // 일반 오류 (flag 정의·설정 로딩·prepare 실패, runner 가 error 만 반환한 경우 등)
	ExitCodeUsage   = 2   // 사용법 오류 (서브커맨드 누락·알 수 없는 서브커맨드). pflag 이 잘못된 플래그에 쓰는 종료 코드(os.Exit(2))와 같은 값
	ExitCodeSigInt  = 130 // SIGINT 수신으로 종료 (128 + 2)
	ExitCodeSigTerm = 143 // SIGTERM 수신으로 종료 (128 + 15)
)

// ExitError : 종료 코드를 실어 나르는 error.
// PrepareHandler, RunHandler, CommandRunHandler 가 반환하면(%w 로 감싸도 됨) CreateAndRun 이 이 코드를 종료 코드로 사용한다.
// Err 가 nil 이면 오류가 아닌 비 0 종료(예: 부분 실패)를 뜻하며, CreateAndRun 은 (Code, nil) 을 반환한다.
type ExitError struct {
	Code int
	Err  error
}

// NewExitError : 종료 코드를 지정한 error 를 만든다. err 는 nil 이어도 된다.
func NewExitError(code int, err error) error {
	return &ExitError{Code: code, Err: err}
}

func (e *ExitError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("exit code %d", e.Code)
	}
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error { return e.Err }

// resolveExit : handler 들이 반환한 error 에서 최종 (종료 코드, error) 를 정한다.
//   - ExitError 가 있으면 그 코드와 Err 를 사용한다. 코드가 0 인데 Err 가 있으면 ExitCodeFail 로 보정한다.
//   - 그 밖의 error 는 ExitCodeFail 이다.
//   - error 가 없으면 fallback 을 종료 코드로 사용한다. (서버 모드의 Stop 코드 등)
func resolveExit(err error, fallback int) (int, error) {
	if err == nil {
		return fallback, nil
	}
	var ee *ExitError
	if errors.As(err, &ee) && ee != nil {
		if ee.Code == ExitCodeOK && ee.Err != nil {
			return ExitCodeFail, ee.Err
		}
		return ee.Code, ee.Err
	}
	return ExitCodeFail, err
}

// signalExitCode : 수신한 시그널에 대응하는 종료 코드 (관례 : 128 + 시그널 번호)
// SIGTERM 이 아닌 시그널은 ExitCodeSigInt 로 처리한다. (notifySignal 은 SIGINT, SIGTERM 만 받음)
func signalExitCode(s os.Signal) int {
	if s == syscall.SIGTERM {
		return ExitCodeSigTerm
	}
	return ExitCodeSigInt
}

// resolveRunExit : CreateAndRun 이 반환할 (종료 코드, error) 를 정한다.
// 일반 모드에서 시그널로 종료를 요청받았다면 종료 코드는 시그널 코드이며,
// Runner 가 취소로 인해 context.Canceled 를 반환한 것은 오류로 취급하지 않는다.
// 취소가 아닌 오류나 종료 코드를 지정한 ExitError 는 그대로 존중한다. (서버 모드는 Stop 에 전달된 코드를 쓴다)
func resolveRunExit(a *appSvc, err error, fallback int) (int, error) {
	if a != nil && a.runAs != RunAsServer {
		if sc := int(a.sigCode.Load()); sc != 0 {
			var ee *ExitError
			if !errors.As(err, &ee) && (err == nil || errors.Is(err, context.Canceled)) {
				return sc, nil
			}
		}
	}
	return resolveExit(err, fallback)
}
