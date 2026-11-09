package scripts

import (
	"context"
	"sync"
	"time"

	"maple-robot/ix"
	"maple-robot/log"
)

const (
	recoverTimeout  = 3 * time.Minute // 资源下载/加载可能较慢
	recoverPoll     = 2 * time.Second
	recoverCooldown = 3 * time.Minute // 防止频繁重启
	recoverClickGap = 8 * time.Second // 兜底点击最小间隔
	// LabelWait 超时后统一再等多久判定卡死 (所有等待一律 timeout + 60s)
	recoverGraceMin = 60 * time.Second
)

var recoverMu = struct {
	sync.Mutex
	inProgress bool
	last       time.Time
}{}

var abortMu = struct {
	sync.RWMutex
	v bool
}{}

// SetAbortTask 恢复后跳过当前任务里剩余的等待与点击, 避免游戏重启后按旧界面盲点。
// runner 在每个任务开始前清除该标志。
func SetAbortTask(v bool) {
	abortMu.Lock()
	abortMu.v = v
	abortMu.Unlock()
}

// AbortTask 返回当前任务是否应被中止。
func AbortTask() bool {
	abortMu.RLock()
	defer abortMu.RUnlock()
	return abortMu.v
}

// Recover 卡死恢复: 强制重启游戏 -> 走完启动/登录/加载 -> 回到主界面。
// 成功判据是 LabelCheck("世界-电量")。内部只用 LabelCheck 轮询, 不调用
// LabelWait, 避免恢复过程中再次触发卡死恢复。
//
// 重启后实测界面序列: 启动 icon -> 世纪天成 logo -> 健康忠告 -> 资源版本
// -> 载入平台信息 -> 登录页(点击开始/连接服务器) -> 加载画面 -> 世界界面。
// 绝大多数阶段只需等待; 角色选择页与退出确认框需要点击兜底。
func Recover(ctx context.Context) bool {
	recoverMu.Lock()
	if recoverMu.inProgress || time.Since(recoverMu.last) < recoverCooldown {
		recoverMu.Unlock()
		log.Warn(ctx, "卡死恢复跳过: 冷却中或正在恢复")
		return false
	}
	recoverMu.inProgress = true
	recoverMu.Unlock()
	defer func() {
		recoverMu.Lock()
		recoverMu.inProgress = false
		recoverMu.last = time.Now()
		recoverMu.Unlock()
		// 无论成功与否, 当前任务的后续动作都不再可信
		SetAbortTask(true)
	}()

	SetAbortTask(false)
	log.Warn(ctx, "卡死恢复: 重启游戏")
	if err := ix.RestartGame(); err != nil {
		log.Error(ctx, "卡死恢复: 重启游戏失败", "err", err)
		return false
	}
	SleepCtx(ctx, 3*time.Second)

	start := time.Now()
	ddl := start.Add(recoverTimeout)
	lastClick := time.Time{}
	for time.Now().Before(ddl) {
		if ctx.Err() != nil {
			log.Warn(ctx, "卡死恢复中止: 已停止")
			return false
		}
		if LabelCheck(ctx, "世界-电量") {
			log.Info(ctx, "卡死恢复完成: 已回到主界面", "label", "世界-电量", "cost", time.Since(start))
			return true
		}
		switch {
		case LabelCheck(ctx, "角色选择-服务器"):
			// 游戏通常记住上次登录的角色, 直接点"游戏开始"
			if time.Since(lastClick) >= recoverClickGap {
				log.Info(ctx, "卡死恢复: 角色选择页, 点击游戏开始")
				LabelClick(ctx, "角色选择-游戏开始")
				lastClick = time.Now()
			}
		case LabelCheck(ctx, "登录-退出"), LabelCheck(ctx, "启动-适龄提示"):
			// 登录页: "点击开始"实测不点也会自动进入, 这里只做加速/兜底
			if time.Since(lastClick) >= recoverClickGap {
				log.Info(ctx, "卡死恢复: 登录/启动页, 点击开始")
				LabelClick(ctx, "登录-点击开始")
				lastClick = time.Now()
			}
		case LabelCheck(ctx, "通用-游戏结束-否", "通用-游戏结束-返回角色界面", "通用-游戏结束-是"):
			log.Info(ctx, "卡死恢复: 关闭退出确认框")
			LabelClick(ctx, "通用-游戏结束-否")
			lastClick = time.Now()
		default:
			// 启动画面/健康忠告/资源下载/平台信息/加载画面: 只需等待
			if time.Since(start) > 45*time.Second && time.Since(lastClick) >= 20*time.Second {
				log.Info(ctx, "卡死恢复: 长时间无进展, 兜底点击开始")
				LabelClick(ctx, "登录-点击开始")
				lastClick = time.Now()
			}
		}
		SleepCtx(ctx, recoverPoll)
	}
	log.Error(ctx, "卡死恢复超时: 未回到主界面", "cost", time.Since(start))
	return false
}
