# Wails 앱 개발

[Wails 3](https://github.com/wailsapp/wails)로 GUI 앱이나 iOS(iPadOS) 앱을 만들 때 `apps`를 쓰는 방법이다. 라이프사이클의 일반적인 흐름은 [README](../README.md)의 "apps: 앱 라이프사이클"을 먼저 본다.

- `apps`는 Wails를 import하지 않는다. 앱이 Wails의 훅을 `apps`의 함수에 연결하는 방식이다.
- 이 문서는 Wails v3.1.0 기준으로 확인했다. Wails 3과 Wails의 iOS 지원은 아직 베타 단계라서 API가 바뀔 수 있다. 아래 코드는 연결 방법을 보이는 예이며, 이름이 다르면 사용하는 Wails 버전의 문서를 따른다.

## 왜 연결이 필요한가

CLI나 서버 앱은 종료 요청이 시그널(`Ctrl+C`, `SIGTERM`)로 오고 `apps`가 그것을 처리한다. GUI 앱은 **사용자가 창을 닫거나 메뉴에서 종료하는 것**이 종료의 시작이고, 저장하지 않은 변경이 있으면 종료를 막고 확인을 받아야 할 수 있다. 이 종료 요청은 Wails가 받으므로 앱이 다음 두 가지를 `apps`에 알려 주어야 한다.

- **종료해도 되는가?** → `apps.CanClose`
- **종료가 확정되었다.** → `apps.Shutdown` (Finalizer를 실행한다)

## 연결

| Wails 요소 | 연결 | 하는 일 |
|---|---|---|
| `app.Run()` | `CreateAndRun`의 Runner 안에서 호출 | 설정, 로거, 기동 로그, Prepare는 `app.Run()` 전에 끝난다 |
| `Options.ShouldQuit` | `apps.CanClose("quit")` | 종료를 허용하는지 묻는다 |
| 창의 `WindowClosing` 훅 | `apps.CanClose("close")`가 `false`이면 `e.Cancel()` | 창을 닫아도 되는지 묻는다 |
| `Options.OnShutdown` | `apps.Shutdown()` | 종료를 확정하고 Finalizer를 실행한다 |

```go
apps.CreateAndRun("myapp", run,
	apps.WithCloseGuard(func(reason string) bool {
		return !hasUnsavedChanges() // false 이면 종료를 취소한다. reason 은 "quit" 또는 "close"
	}),
	apps.WithFinalizer(closeResources),
)

func run(ctx context.Context) error {
	app := application.New(application.Options{
		ShouldQuit: func() bool { return apps.CanClose("quit") },
		OnShutdown: apps.Shutdown,
	})
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "myapp", URL: "/"})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !apps.CanClose("close") {
			e.Cancel()
		}
	})
	return app.Run()
}
```

## 동작 규칙

- **`apps.CanClose`는 상태를 바꾸지 않는다.** 등록한 `CloseGuard`의 결과만 돌려준다. 종료가 취소되면 앱은 계속 실행되어야 하므로, `STOPPING`으로 가는 것과 루트 컨텍스트 취소는 종료가 확정되는 `apps.Shutdown`에서만 일어난다.
- `CloseGuard`가 없으면 `CanClose`는 항상 `true`이다. 이미 종료 중(`STOPPING` 이후)이면 가드를 부르지 않고 `true`를 돌려준다. 가드가 패닉하면 오류를 기록하고 `true`로 처리한다(종료를 영구히 막지 않기 위함).
- Wails는 마지막 창을 닫으면 `WindowClosing` 훅 뒤에 `ShouldQuit`을 한 번 더 부른다. 두 경로가 같은 `CanClose`를 부르므로 `CloseGuard`는 호출될 때마다 현재 상태로 판단해야 하며 같은 시점에는 같은 결과를 내야 한다.
- `apps.Shutdown`은 `OnShutdown`에서 부른다. 일부 플랫폼에서는 `app.Run()`이 반환되지 않을 수 있어서 Finalizer는 `app.Run()` 뒤가 아니라 `Shutdown`에서 실행된다. 이미 실행 중이면 끝날 때까지 기다린 뒤 반환한다.
- Wails도 시그널을 처리하므로 시그널 경로와 `Shutdown`이 겹칠 수 있다. 종료 처리는 한 번만 실행되므로 문제없다.
- 실행 모드는 `RunAsNormal`이다. Runner가 `app.Run()`으로 블록되는 구조가 일반 앱과 같기 때문이다.
- Wails가 만드는 컨텍스트(`app.Context()`, 서비스 시작 때 전달되는 컨텍스트)는 쓰지 않는다. 모듈이 따르는 컨텍스트의 기준은 `apps`의 루트 컨텍스트이다. Wails 서비스 안의 코드가 필요하면 서비스를 만들 때 인자로 넘긴다.

### 종료 흐름

```
사용자가 창을 닫는다
  └─ WindowClosing 훅 → apps.CanClose("close")   false 이면 e.Cancel() 로 종료를 취소하고 계속 실행
  └─ ShouldQuit       → apps.CanClose("quit")    false 이면 종료를 취소
       (허용)
  └─ OnShutdown       → apps.Shutdown()          STOPPING → FINALIZING → DESTROYED, Finalizer 실행
```

## iOS(iPadOS)

iOS 앱은 세 가지가 데스크톱과 다르다.

**1. 프로세스 인자를 통제하지 못한다.** UIKit이 시작된 뒤 앱의 `main`이 호출되고, Xcode, 시뮬레이터, `devicectl`이 `-NSDocumentRevisionsDebugMode YES` 같은 시스템 인자를 `os.Args`에 붙일 수 있다. 기본 동작은 이를 flag로 파싱하다가 알 수 없는 flag에서 pflag이 프로세스를 종료 코드 2로 끝낸다. `WithArgs(nil)`로 프로세스 인자를 파싱하지 않게 한다. 이때 flag는 기본값, 설정 파일, 환경변수로 정해진다. (알 수 없는 flag를 무시하는 방식은 제공하지 않는다. 대시 하나로 시작하는 여러 글자 인자를 단축 flag 묶음으로 해석해서, `h`가 들어 있으면 도움말 요청으로 종료하는 경우가 있기 때문이다)

**2. 로그 경로 기본값을 쓸 수 없다.** 기본값 `./logs`는 현재 디렉터리 기준이라 iOS에서 쓸 수 없다. `WithLoggerInitializer` 핸들러에서 `LogBasePath`를 앱 샌드박스 경로로 바꾼다. 로그를 파일로 남기지 않으려면 `LogBasePath`를 비운다. 로거를 만들지 않으면(`WithLoggerInitializer` 생략) `logs` 호출은 아무것도 하지 않고 로그 디렉터리도 만들지 않는다.

```go
apps.CreateAndRun("myapp", runner,
	apps.WithArgs(nil),             // os.Args 를 파싱하지 않는다
	apps.WithConfigRequired(false), // 샌드박스에는 설정 파일이 없다
	apps.WithLoggerInitializer(func(c *apps.BaseAppConf) error {
		c.LogBasePath = filepath.Join(sandboxDir, "logs")
		return apps.InitLogger(c)
	}),
	apps.WithFinalizer(finalize))
```

**3. `OnShutdown`이 호출되지 않는다.** Wails v3는 iOS에서 `OnShutdown`을 호출하지 않는다(종료 정리 경로가 데스크톱에만 있다). iOS가 주는 종료 알림은 `ApplicationWillTerminate` 이벤트뿐이고, OS가 항상 보내지는 않는다(백그라운드 상태에서 종료되면 오지 않는다). 그래서 이 이벤트에도 `Shutdown`을 연결하되, 이벤트가 오지 않으면 Finalizer가 실행되지 않을 수 있다는 전제로 설계한다. Finalizer에 의존하지 말고 `DidEnterBackground` 같은 시점에 데이터를 저장해서 지킨다.

```go
app.Event.OnApplicationEvent(events.IOS.ApplicationWillTerminate, func(*application.ApplicationEvent) {
	apps.Shutdown() // 여러 번 불려도 한 번만 실행된다
})
```

시그널 등록(`signal.Notify`)은 iOS에서도 동작에 영향이 없다고 판단했지만 기기에서는 확인하지 않았다.
