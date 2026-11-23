# rcnd-common

RCND 프로젝트의 여러 서비스가 공유하는 공통 라이브러리.

## 설치

`go get`이 아니라 저장소를 clone한 뒤 Go workspace로 연결해서 사용한다.

### 1. workspace 디렉터리 구성

```bash
mkdir rcn && cd rcn
git clone https://github.com/gtcheols/rcnd-common.git
git clone https://github.com/gtcheols/<your-service>.git
```

### 2. go.work 생성

```bash
go work init ./rcnd-common ./<your-service>
```

이미 workspace가 있다면:

```bash
go work use ./rcnd-common
```

### 3. 사용

서비스 코드에서 모듈 경로로 import한다.

```go
import "rcnd-proj.com/rcnd-common/logs"
```

workspace 안에서는 `go.work`가 `rcnd-proj.com/rcnd-common`을 로컬 디렉터리로 해석하므로 `go get`이나 `GOPRIVATE` 설정이 필요 없다.

요구 사항: Go 1.27+

> **주의**: `go.work`는 보통 커밋하지 않는다. workspace 밖(CI 등)에서 서비스를 빌드할 때는 CI에서 `go.work`를 생성하거나, 서비스 `go.mod`에 `replace rcnd-proj.com/rcnd-common => ../rcnd-common`을 둔다.

## 패키지

| 패키지 | 설명 |
|--------|------|
| apps  | 애플리케이션 기본 구조와, Viper·pflag·환경변수를 통합한 App Config 제공 |
| dss   | 데이터 저장소 구조체 제공 (`CacheStore`, `LRUCacheStore`, `MapStore`) |
| logs  | 로거와 console/file 로그 핸들러 제공 (`Init`, `WithConsoleWriter`, `WithLevel`, `OpenFile`, `Close`) |
| utils | 문자열·날짜 유틸리티와 context 관련 헬퍼 제공 |
| dbs   | 예정 |

## logs 사용

```go
// 1) 직접 초기화 : 콘솔 끄기 / 콘솔을 stderr 로 / 레벨 지정 / 파일 로그
f, _ := logs.OpenFile("/tmp/myapp-logs", "myapp")     // <dir>/myapp-YYYYMMDD.log
logs.Init(f, logs.WithConsoleFlag(false), logs.WithLevel(slog.LevelDebug))
defer logs.Close()                                    // OpenFile 로 연 파일을 닫는다

logs.Init(nil, logs.WithConsoleWriter(os.Stderr))     // 콘솔 로그만, stderr 로

// 2) apps 가 설정으로 초기화 (옵트인)
apps.CreateAndRun("myapp", nil, apps.WithLoggerInitializer(apps.DefaultLoggerInitializer())) // 항상 설정대로 초기화

apps.CreateAndRun("myapp", nil, apps.WithLoggerInitializer(func(c *apps.BaseAppConfVo) error {
    if os.Getenv("MYAPP_DEBUG") != "1" {
        return nil                                                    // 켜지 않으면 logs 는 아무것도 하지 않는다
    }
    return apps.InitLogger(c, logs.WithConsoleFlag(false), logs.WithLevel(slog.LevelDebug))
}))
```

- `apps.InitLogger(conf, opts...)` : 설정으로 기본 로거를 초기화한다. 콘솔은 `console_log`, 파일은 `<log_base_path>/<log_prefix 또는 앱 이름>-YYYYMMDD.log`, 레벨은 `verbose`(true 면 Debug, 아니면 Info)를 따르고, `opts` 로 덮어쓸 수 있다. `log_base_path` 의 기본값은 `logs.DefaultBasePath`(`./logs`, 실행하는 현재 위치 아래)이고 비워서 지정하면 파일은 쓰지 않는다. 로그 파일은 모든 Finalizer 가 끝난 뒤 apps 가 닫는다.
- `apps.WithLoggerInitializer(h)` : 로거 초기화 핸들러를 등록한다. 설정 로딩 후 **모든 prepare 보다 먼저** 한 번 실행되므로(등록 순서와 무관) 이후 단계에서 로그를 남길 수 있다. 핸들러 안에서 `InitLogger` 를 호출하며, 환경변수나 서브커맨드(`apps.CommandName()`)에 따라 조건부로 켤 수 있다. 오류를 반환하면 prepare 실패와 같이 처리된다.
- `apps.DefaultLoggerInitializer(opts...)` : 설정 그대로 `InitLogger(conf, opts...)` 를 호출하는 기본 핸들러를 만든다. `WithLoggerInitializer` 에 넘겨 별다른 코드 없이 로거를 초기화할 때 쓴다. `WithLoggerInitializer` 를 지정하지 않으면 apps 는 logs 를 건드리지 않는다.
- 설정 키와 환경변수 : `console_log`(`--consoleLog`, `APP_CONSOLE_LOG`), `log_base_path`(`--logBasePath`, `APP_LOG_BASE_PATH`), `log_prefix`(`--logPrefix`, `APP_LOG_PREFIX`), `verbose`(`--verbose`, `APP_VERBOSE`). 환경변수가 플래그보다 우선한다.
- API 로그(서버 인터페이스 로그) : `logs.NewAPILogger(fileOut, opts...)` 로 전용 로거(`*APILogger`, `Log`·`Close`)를 만든다. 레벨은 `logs.LevelAPI`(INFO 바로 위)로 고정이며 `WithLevel` 의 영향을 받지 않는다. 파일(JSON)에는 `level` 필드가 없고, 콘솔은 기본으로 끄며 켜면 `[API ]` 로 표시한다. 여러 개 만들어 쓸 수 있다.
- 패키지 함수 `logs.API(...)` : `logs.InitAPI(fileOut, opts...)`(또는 `SetDefaultAPI`)로 기본 API 로거를 지정하면 그쪽으로, 지정하지 않으면 기본 로거(`logs.Init`)로 기록한다. `logs.Close()` 는 기본 로거와 기본 API 로거의 파일을 모두 닫는다.
- 테스트 코드 : `logs/logtest` 의 `logtest.Init(t, opts...)` 로 기본 로거를 초기화한다. 디버그 로그가 해당 테스트의 `t.Log` 로 출력되고(`-v` 또는 실패 시 표시), 테스트가 끝나면 자동으로 해제된다. `logtest.Init(t, logtest.Silent())` 는 아무것도 출력하지 않고, `logtest.Init(t, logs.WithLevel(slog.LevelInfo))` 처럼 `logs` 옵션도 쓸 수 있다. 기본 로거는 전역이므로 `t.Parallel()` 테스트에서는 `logs.NewLogger(...)` 로 만든 로거를 주입한다.
- 기존 `logs.InitForDev(w)` 와 `logs.NewLogger(...)` 는 그대로 동작한다.

## common 편입 기준

코드를 common에 올릴지는 아래 기준으로 판단한다.

| 기준 | 내용 |
|---|---|
| 재사용 | 두 개 이상의 프로젝트가 같은 코드를 이미 갖고 있거나 갖게 될 것으로 예상한다. 아직 쓰이지 않아도 이후 프로젝트가 쓰도록 둘 수 있으며, 사용처가 없다는 이유만으로 제거하지 않는다 |
| 스타일 통일 | 프로젝트마다 다르게 쓰던 표현(값 선택, 기본값 처리 등)을 공통 함수로 두어 코딩 스타일을 일관되게 한다 |
| 도메인 무관 | 특정 서비스의 업무 지식이 없다 |
| 안정성 | API가 작고 쉽게 바뀌지 않는다. 한 번 공개하면 바꾸기 어렵다 |
| 표준 위임 | 표준 라이브러리와 같은 일을 하는 함수는 직접 구현하지 않고 표준 함수에 위임한다. 문자열 처리를 `utils.String` 하나로 쓸 수 있도록 표준과 겹치는 함수도 제공한다 |
| 영역 | 라이프사이클, 컨텍스트, 로깅, DB 접근, 공통 데이터 구조, 변환·문자열·날짜 유틸 중 하나에 속한다 |

패키지 책임과 의존 방향은 다음과 같다. 화살표 왼쪽 패키지는 오른쪽 패키지만 import할 수 있고, 새 코드는 맞는 패키지에 두거나 새 패키지로 만든다.

| 패키지 | import할 수 있는 common 패키지 |
|---|---|
| `ctxs` | 없음 |
| `utils` | 없음 |
| `dss` | `utils` |
| `logs` | `ctxs`, `utils` |
| `dbs` | `ctxs`, `logs`, `dss` |
| `apps` | `ctxs`, `logs`, `utils` |

이 규칙은 `internal/depcheck`의 테스트가 검사한다. `dbs`는 DB 드라이버를 import하지 않으며 드라이버는 사용처가 고른다.

## 개발

```bash
go test ./...
```

## 참고

- [Tutorial: Getting started with multi-module workspaces](https://go.dev/doc/tutorial/workspaces)
- [Go Modules Reference: Workspaces](https://go.dev/ref/mod#workspaces)
