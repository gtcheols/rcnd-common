package ctxs

import "context"

// AppInfo 는 앱을 식별하는 정보이다. 값 타입이므로 조회한 결과를 바꿔도 컨텍스트에는 영향이 없다.
type AppInfo struct {
	AppID      string // app_id
	InstanceID string // instance_id
	Stage      string // stage
}

type appInfoKeyType struct{ _ byte }

var appInfoKey = &appInfoKeyType{}

// WithAppInfo 는 앱 정보를 담은 하위 컨텍스트를 반환한다.
// 앱 정보를 컨텍스트에 넣는 것은 apps 패키지의 몫이며, 사용처는 GetAppInfo 로 조회만 한다.
func WithAppInfo(ctx context.Context, info AppInfo) context.Context {
	return context.WithValue(ctx, appInfoKey, info)
}

// GetAppInfo 는 컨텍스트의 앱 정보를 반환한다. 없으면 (AppInfo{}, false) 이다.
func GetAppInfo(ctx context.Context) (AppInfo, bool) {
	info, ok := ctx.Value(appInfoKey).(AppInfo)
	return info, ok
}
