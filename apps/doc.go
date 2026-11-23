// Package apps 는 앱의 라이프사이클(생성, 설정 로딩, 준비, 실행, 종료)을 관리한다.
//
// 앱이 만든 루트 컨텍스트는 핸들러 인자로 전달되어 모듈, 로그, DB 쿼리까지 이어진다.
// apps 는 ctxs, logs, utils 에 의존하며 dbs 와 Wails 에는 의존하지 않는다.
//
// # iOS, iPadOS 앱
//
// iOS 에서는 UIKit 이 시작된 뒤 앱의 main 이 호출되고, 호출자가 프로세스 인자(os.Args)를 통제하지 못한다.
// Xcode, 시뮬레이터, devicectl 이 -NSDocumentRevisionsDebugMode YES 같은 시스템 인자를 붙일 수 있는데,
// 기본 동작은 이를 flag 로 파싱하다가 알 수 없는 flag 에서 pflag 가 프로세스를 종료한다. (종료 코드 2)
// 이때는 WithArgs(nil) 로 프로세스 인자를 파싱하지 않게 한다.
//
//	apps.CreateAndRun("myapp", runner,
//		apps.WithArgs(nil),             // os.Args 를 파싱하지 않는다
//		apps.WithConfigRequired(false), // 샌드박스에는 설정 파일이 없다
//		apps.WithLoggerInitializer(func(c *apps.BaseAppConf) error {
//			c.LogBasePath = filepath.Join(sandboxDir, "logs") // 기본값 ./logs 는 cwd 상대 경로라 iOS 에서 쓸 수 없다
//			return apps.InitLogger(c)
//		}),
//		apps.WithFinalizer(finalize))
//
// 로그를 파일로 남기지 않으려면 핸들러에서 c.LogBasePath 를 비운다. 로거를 만들지 않으면(WithLoggerInitializer 생략) logs 호출은 아무것도 하지 않는다.
//
// 종료 처리는 Wails 의 OnShutdown 이 부르는 Shutdown 으로 실행하는데, Wails v3 는 iOS 에서 OnShutdown 을 호출하지 않는다.
// iOS 의 종료 알림은 ApplicationWillTerminate 이벤트뿐이며 OS 가 항상 보내지는 않는다(백그라운드 상태에서 종료되면 오지 않는다).
// 따라서 iOS 에서는 이 이벤트에도 Shutdown 을 연결하고, 오지 않는 경우에는 Finalizer 가 실행되지 않을 수 있다고 보고 설계한다.
// (Finalizer 에 의존하지 않고 DidEnterBackground 에서 저장하는 식으로 데이터를 지킨다)
//
//	app.Event.OnApplicationEvent(events.IOS.ApplicationWillTerminate, func(*application.ApplicationEvent) { apps.Shutdown() })
package apps
