// Package apps 는 앱의 라이프사이클(생성, 설정 로딩, 준비, 실행, 종료)을 관리한다.
//
// 앱이 만든 루트 컨텍스트는 핸들러 인자로 전달되어 모듈, 로그, DB 쿼리까지 이어진다.
// apps 는 ctxs, logs, utils 에 의존하며 dbs 와 Wails 에는 의존하지 않는다.
package apps
