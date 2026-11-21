// Package dbs 는 표준 database/sql 위에서 이름 기반 파라미터 바인딩, 결과의 struct 매핑,
// SQL 빌더, 컨텍스트 기반 트랜잭션, 쿼리 로깅을 제공한다.
//
// SQL 은 소스 코드 안에 두고, 값은 항상 드라이버의 바인딩으로 전달한다. DB 드라이버는 포함하지 않으며
// 사용처가 import 한다. dbs 는 ctxs, logs, dss 에 의존하고 apps 에는 의존하지 않는다.
package dbs
