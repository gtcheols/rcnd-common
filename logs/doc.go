// Package logs 는 log/slog 기반의 콘솔·파일 로그를 제공한다.
//
// 컨텍스트를 받는 함수(...Context)는 ctxs 의 요청 ID와 컨텍스트 속성을 로그에 붙인다.
// 컨텍스트를 받지 않는 함수는 속성을 붙이지 않는다. logs 는 ctxs 와 utils 에 의존한다.
package logs
