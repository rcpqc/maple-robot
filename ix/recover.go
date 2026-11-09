package ix

import (
	"context"
	"log"
	"sync"
	"time"
)

// AppEvent 是设备层恢复流程中可注册回调的节点。
type AppEvent int

const (
	AppStopped AppEvent = iota // 游戏进程被关闭后
	AppStarted                 // 游戏进程重新启动后
)

const (
	recoverCooldown = 3 * time.Minute // 防止频繁重启
	bootWait        = 3 * time.Second // 进程起来后再让业务回调检查界面
)

type appCallback func(context.Context)

var (
	cbMu        sync.RWMutex
	callbacks   = map[AppEvent][]appCallback{}
	recoverMu   sync.Mutex
	inProgress  bool
	lastRecover time.Time
)

// OnAppEvent 注册 App 关闭/启动时的业务回调, 按注册顺序同步执行。
func OnAppEvent(e AppEvent, fn appCallback) {
	cbMu.Lock()
	callbacks[e] = append(callbacks[e], fn)
	cbMu.Unlock()
}

func fire(ctx context.Context, e AppEvent) {
	cbMu.RLock()
	fns := append([]appCallback(nil), callbacks[e]...)
	cbMu.RUnlock()
	for _, fn := range fns {
		fn(ctx)
	}
}

// Recover 设备层恢复: 关闭并重启游戏, 在关键节点触发业务回调。
// App 启动后的回调负责走完业务启动流程(直到世界界面)。
// 返回是否真的执行了重启; 冷却中或正在恢复时返回 false。
func Recover(ctx context.Context) bool {
	recoverMu.Lock()
	if inProgress || time.Since(lastRecover) < recoverCooldown {
		recoverMu.Unlock()
		log.Printf("[ix] recover skipped: cooling down or in progress")
		return false
	}
	inProgress = true
	recoverMu.Unlock()
	defer func() {
		recoverMu.Lock()
		inProgress = false
		lastRecover = time.Now()
		recoverMu.Unlock()
	}()

	if err := StopGame(); err != nil {
		log.Printf("[ix] stop game failed: %v", err)
		return false
	}
	fire(ctx, AppStopped)
	if err := StartGame(); err != nil {
		log.Printf("[ix] start game failed: %v", err)
		return false
	}
	// 等进程起来再让业务回调检查界面
	select {
	case <-ctx.Done():
		return false
	case <-time.After(bootWait):
	}

	fire(ctx, AppStarted)
	return true
}
