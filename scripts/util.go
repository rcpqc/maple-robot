package scripts

import (
	"context"
	"time"
)

// SleepCtx 可被 ctx 取消的睡眠。
// 任务流程中的 time.Sleep 无法响应"停止"操作，会导致点击停止后
// 仍需等待睡眠结束才真正退出，因此统一改用本函数。
func SleepCtx(ctx context.Context, d time.Duration) {
	if ctx.Err() != nil {
		return
	}
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
