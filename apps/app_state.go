package apps

type AppState string

// application life cycle : created, preparing, running, stopping, finalizing, destroyed
//
//	CREATED → PREPARING → RUNNING → STOPPING → FINALIZING → DESTROYED
//
// Prepare 가 실패하면 RUNNING, STOPPING 을 거치지 않고 PREPARING → FINALIZING 으로 전이한다.
// 상태는 한 방향으로만 바뀌며 되돌리지 않는다.
const (
	AppCreated    AppState = "CREATED"
	AppPreparing  AppState = "PREPARING"
	AppRunning    AppState = "RUNNING"
	AppStopping   AppState = "STOPPING"
	AppFinalizing AppState = "FINALIZING"
	AppDestroyed  AppState = "DESTROYED"
)

// stateOrder : 상태의 진행 순서. 전이는 순서가 앞으로 갈 때만 허용한다.
var stateOrder = map[AppState]int{
	AppCreated:    0,
	AppPreparing:  1,
	AppRunning:    2,
	AppStopping:   3,
	AppFinalizing: 4,
	AppDestroyed:  5,
}

// getState : 현재 상태 (시그널 고루틴과 메인 흐름이 함께 바꾸므로 잠금으로 보호한다)
func (v *appSvc) getState() AppState {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.state
}

// advance : 상태를 to 로 전이한다. to 가 현재 상태보다 앞(또는 같은) 단계이면 아무것도 하지 않고 false 를 반환한다.
// (예 : 시그널로 STOPPING 이 된 뒤 메인 흐름이 RUNNING 으로 되돌리지 못한다)
func (v *appSvc) advance(to AppState) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if stateOrder[to] <= stateOrder[v.state] {
		return false
	}
	v.state = to
	return true
}

// advanceFrom : 현재 상태가 from 일 때만 to 로 전이한다. (RUNNING 일 때만 STOPPING 이 되는 경우 등)
func (v *appSvc) advanceFrom(from, to AppState) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != from {
		return false
	}
	v.state = to
	return true
}
