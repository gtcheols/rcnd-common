# rcnd-common

여러 Go 서비스가 함께 쓰는 공통 라이브러리이다. 앱의 라이프사이클, 요청 컨텍스트, 로깅, `database/sql` 위의 가벼운 DB 접근, 공통 데이터 구조와 유틸리티를 한 모듈로 제공한다.

- **컨텍스트가 처음부터 끝까지 이어진다**: 앱이 만든 루트 컨텍스트가 핸들러, 모듈, 로그, DB 쿼리까지 전달되어 취소·마감·요청 ID가 일관되게 흐른다.
- **외부 의존성이 작다**: 표준 라이브러리와 `viper`, `pflag`, `godotenv`만 쓴다. DB 드라이버는 사용처가 고른다.
- **작은 API**: 기능마다 함수 하나, 표준과 겹치는 일은 표준에 위임한다(편입 기준 참조).

요구 사항: Go 1.27 이상

## 패키지

| 패키지 | 설명 |
|---|---|
| `apps` | 앱 라이프사이클(생성, 설정 로딩, 준비, 실행, 종료)과 flag·환경변수·설정 파일을 통합한 앱 설정. 시그널과 Wails 종료 처리 |
| `ctxs` | 앱 정보, 요청 ID, 컨텍스트 속성, 마감을 분리한 하위 컨텍스트 |
| `logs` | `slog` 기반 콘솔·파일 로거. 컨텍스트의 요청 ID와 속성을 로그에 자동으로 붙이고 민감한 값을 마스킹. 테스트 도우미 `logs/logtest` |
| `dbs` | `database/sql` 위의 `:name` 파라미터 바인딩, 구조체 매핑, SQL 빌더, 컨텍스트 트랜잭션, 쿼리 로그 |
| `dss` | 데이터 구조: `LRUCacheStore`, `CacheStore`(TTL), `MapStore`(느슨한 형 변환) |
| `utils` | 문자열·날짜·형변환 유틸리티 |

의존 방향은 `ctxs`, `utils`가 가장 아래이고 `dss` → `utils`, `logs` → `ctxs`·`utils`, `dbs` → `ctxs`·`logs`·`dss`, `apps` → `ctxs`·`logs`·`utils`이다(`internal/depcheck`가 테스트로 검사한다).

## 설치

모듈 경로는 `github.com/gtcheols/rcnd-common`이다.

```bash
go get github.com/gtcheols/rcnd-common@v0.9.0
```

현재 `v0.9`대이다. 1.0 이전에는 API가 바뀔 수 있으므로 `@latest` 대신 버전을 고정해서 쓰고, 올릴 때는 변경 내용을 확인한다.

서비스 코드에서는 패키지 단위로 import한다.

```go
import (
	"github.com/gtcheols/rcnd-common/apps"
	"github.com/gtcheols/rcnd-common/ctxs"
	"github.com/gtcheols/rcnd-common/logs"
)
```


## 빠른 시작

가장 작은 예제는 [`examples/hello`](examples/hello/main.go)이다.

```bash
go run ./examples/hello --name kim
```

```
[INFO] app started app_id=hello instance_id=... stage=local ...
[INFO] prepare stage=local
[INFO] [01a20671-...] hello name=kim
[INFO] [01a20671-...] done name=kim
[INFO] finalize
[INFO] finalizers done count=1 ...
```

`Ctrl+C`로 종료하면 컨텍스트가 취소되어 실행 중인 작업이 중단되고 Finalizer가 실행된다.

## apps: 라이프사이클

```go
func main() {
	exitCode, err := apps.CreateAndRun("myapp", run,
		apps.WithVersion("1.0", "build"),
		apps.WithPreparer(prepare),   // func(ctx, conf *apps.BaseAppConf) error
		apps.WithFinalizer(finalize), // func(ctx)
	)
	if err != nil {
		logs.StdErr("실행 실패: %v", err)
	}
	os.Exit(exitCode)
}

func run(ctx context.Context) error { /* ctx 는 종료 시그널로 취소된다 */ return nil }
```

- 상태는 `CREATED → PREPARING → RUNNING → STOPPING → FINALIZING → DESTROYED`로 전이하며 `apps.State()`로 조회한다.
- 종료 처리는 한 곳으로 모여 시그널, `Stop`, 정상 종료가 겹쳐도 Finalizer는 한 번만 실행된다. Finalizer는 취소되지 않은 컨텍스트로 `shutdown_timeout`(기본 30초) 안에 끝나야 하며, 넘으면 경고만 남기고 강제 중단하지 않는다.
- 서브커맨드는 `apps.WithCommand`로 등록한다.
- Wails 같은 GUI 런타임은 `apps.WithCloseGuard`, `apps.CanClose(reason)`, `apps.Shutdown()`으로 종료를 연결한다(Wails를 import하지 않는다).
- iOS(iPadOS) 앱은 호출자가 `os.Args`를 통제하지 못하고 시스템 인자(`-NSDocumentRevisionsDebugMode YES` 등)가 붙을 수 있다. 기본 동작은 알 수 없는 flag에서 종료하므로 `apps.WithArgs(nil)`로 프로세스 인자를 파싱하지 않게 한다. 로그 경로(기본 `./logs`)는 `WithLoggerInitializer` 안에서 `c.LogBasePath`로 앱 샌드박스 경로로 바꾼다. Wails는 iOS에서 `OnShutdown`을 호출하지 않으므로 `ApplicationWillTerminate` 이벤트에도 `apps.Shutdown()`을 연결하되, 이 이벤트가 오지 않을 수 있어 Finalizer에 의존하지 않도록 설계한다. 자세한 내용은 `apps` 패키지 문서를 본다.

## ctxs: 요청 컨텍스트

```go
ctx = ctxs.WithRequestID(ctx, r.Header.Get("X-Request-ID")) // 비어 있으면 uuid v7 자동 생성
ctx = ctxs.WithAttr(ctx, "user_id", 7)                      // 이후 로그에 자동으로 붙는다

sub, cancel := ctxs.NewChild(ctx, ctxs.ChildTimeout(5*time.Second)) // 마감을 분리, 값과 속성은 유지
defer cancel()
```

## logs: 컨텍스트 로그

```go
logs.InfoContext(ctx, "order created", "order_id", id)
// [INFO] [<request_id>] order created user_id=7 order_id=...
```

`...Context` 함수는 컨텍스트의 요청 ID와 속성을 붙이고, 컨텍스트 없는 기존 함수(`logs.Info` 등)는 그대로 동작한다. 파일 로그는 JSON이며 `email`, `token`, `password`, `secret`, `note` 값은 항상 마스킹한다.

## dbs: DB 접근

```go
db := dbs.New(sqlDB) // 또는 dbs.Open(cfg) — 드라이버는 사용처가 import 한다

users, err := dbs.Select[User](ctx, db,
	"SELECT id, name FROM users WHERE status = :status AND id IN (:ids)",
	dbs.P{"status": "active", "ids": []int64{1, 2, 3}})

err = dbs.RunTx(ctx, db, func(ctx context.Context) error {
	_, err := dbs.Insert(ctx, db, "INSERT INTO users (name) VALUES (:name)", u)
	return err // nil 이면 커밋, 오류·panic 이면 롤백. 같은 ctx 의 쿼리는 자동으로 참여한다
})

b := dbs.NewSQLBuilder("SELECT id, name FROM users").
	WhereIf(name != "", "name LIKE :name", dbs.P{"name": "%" + name + "%"}).
	OrderBy("id").Limit(20)
q, params, err := b.Build()
```

- `:name` 바인딩은 구조체, 맵, `dbs.P`를 받고 슬라이스는 `IN` 목록으로 펼쳐진다. 값은 SQL에 합쳐지지 않는다.
- 결과는 `db` 태그(없으면 필드 이름 소문자)로 구조체에 매핑한다. `SelectOne`은 정확히 한 건을 요구하며 없으면 `dbs.ErrNotFound`이다.
- 쿼리 로그에 요청 ID, 소요 시간, 행 수, 트랜잭션 여부가 남고 기본 100ms 이상이면 `slow query suspected` 경고를 남긴다. 파라미터는 `log_params`로 켠 때만 기록하며 민감한 키는 마스킹한다.
- `SQLBuilder`의 SQL 조각은 상수 문자열이어야 한다(사용자 입력을 넣지 않는다).
- 실행 가능한 전체 예는 [`dbs/example_test.go`](dbs/example_test.go)이다.

## dss, utils

```go
c := dss.NewLRUCacheStore[string](100)           // 항목 수 상한 LRU
m := dss.NewMapStore(map[string]any{"port": " 8080 "})
port, ok := m.GetInt("port", 80)                 // 8080, true

utils.String.Default(val, "fallback")            // 빈 문자열이면 기본값
n, ok := utils.ToInt64("12")                     // 정수·실수·문자열·json.Number
utils.IfThenElse(n > 0, "positive", "other")     // 삼항 선택(두 값이 모두 먼저 계산된다)
```

## 로그 상세


```go
// 1) 직접 초기화 : 콘솔 끄기 / 콘솔을 stderr 로 / 레벨 지정 / 파일 로그
f, _ := logs.OpenFile("/tmp/myapp-logs", "myapp")     // <dir>/myapp-YYYYMMDD.log
logs.Init(f, logs.WithConsoleFlag(false), logs.WithLevel(slog.LevelDebug))
defer logs.Close()                                    // OpenFile 로 연 파일을 닫는다

logs.Init(nil, logs.WithConsoleWriter(os.Stderr))     // 콘솔 로그만, stderr 로

// 2) apps 가 설정으로 초기화 (옵트인)
apps.CreateAndRun("myapp", nil, apps.WithLoggerInitializer(apps.DefaultLoggerInitializer())) // 항상 설정대로 초기화

apps.CreateAndRun("myapp", nil, apps.WithLoggerInitializer(func(c *apps.BaseAppConf) error {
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
GOWORK=off go vet ./...
GOWORK=off go test -race ./...
CGO_ENABLED=0 GOWORK=off go build ./...   # cgo 없이 빌드된다
GOWORK=off go fix -diff ./...             # 현대화 제안 확인
```

- `go.work`가 있는 상위 디렉터리에서 작업한다면 `GOWORK=off`를 붙인다.
- `dbs`의 테스트는 `modernc.org/sqlite`(순수 Go, 테스트 전용)를 쓴다. PostgreSQL 서버를 대상으로 한 통합 테스트는 없으며 `$1` 변환과 DSN 조립만 단위 테스트로 검증한다.
- 벤치마크: `go test -bench . ./ctxs ./logs ./dbs`.

### 서비스와 함께 개발할 때 (Go workspace)

일반 사용자는 이 절이 필요 없다. 이 라이브러리를 고치면서 서비스에 바로 반영해 보려면 저장소를 clone한 뒤 서비스와 함께 Go workspace로 묶는다. 같은 모듈 경로를 로컬 디렉터리로 해석하므로 서비스는 수정한 로컬 소스를 그대로 쓴다.

```bash
mkdir rcn && cd rcn
git clone https://github.com/gtcheols/rcnd-common.git
git clone https://github.com/gtcheols/<your-service>.git
go work init ./rcnd-common ./<your-service>
```

- `go.work`는 개인 개발 환경 설정이므로 서비스 저장소에 커밋하지 않는다.
- workspace를 쓰지 않으려면 서비스 `go.mod`에 `replace github.com/gtcheols/rcnd-common => ../rcnd-common`을 둘 수도 있다. 이 줄은 커밋하지 않거나 배포 전에 지운다.
- workspace 밖(CI 등)에서는 `go.mod`의 `require`에 적은 공개 버전으로 빌드된다.

## 라이선스

[MIT](LICENSE)

## 참고

- [Tutorial: Getting started with multi-module workspaces](https://go.dev/doc/tutorial/workspaces)
- [Go Modules Reference: Workspaces](https://go.dev/ref/mod#workspaces)
