package scripts

import (
	"context"
	"time"

	"maple-robot/log"
)

const (
	recoverTimeout  = 3 * time.Minute // 资源下载/加载可能较慢
	recoverPoll     = 2 * time.Second
	recoverClickGap = 8 * time.Second // 兜底点击最小间隔
	// LabelWait 超时后统一再等多久判定卡死 (所有等待一律 timeout + 60s)
	recoverGraceMin = 60 * time.Second
)

// BootToWorld 业务启动流程: App 重启后轮询启动/登录/加载阶段,
// 直到 LabelCheck("世界-电量") 命中。由 ix.OnAppEvent(ix.AppStarted, ...) 注册。
//
// 重启后实测界面序列: 启动 icon -> 世纪天成 logo -> 健康忠告 -> 资源版本
// -> 载入平台信息 -> 登录页(点击开始/连接服务器) -> 加载画面 -> 世界界面。
// 绝大多数阶段只需等待; 角色选择页与退出确认框需要点击兜底。
func BootToWorld(ctx context.Context) bool {
	start := time.Now()
	ddl := start.Add(recoverTimeout)
	lastClick := time.Time{}
	for time.Now().Before(ddl) {
		if ctx.Err() != nil {
			log.Warn(ctx, "启动流程中止: 已停止")
			return false
		}
		if LabelCheck(ctx, "世界-电量") {
			log.Info(ctx, "启动流程完成: 已回到主界面", "label", "世界-电量", "cost", time.Since(start))
			return true
		}
		switch {
		case LabelCheck(ctx, "登录-需要授权"):
			// 微信/QQ 授权页: 自动化无法完成, 记录异常交给人工, 避免空转 3 分钟
			log.Error(ctx, "启动流程异常", "reason", "游戏未登录需要人工授权", "label", "登录-需要授权")
			return false
		case closeEntryOverlays(ctx):
			// 日程卡/宠物促销卡/自动战斗结算弹窗: 关掉后下一轮再检查世界界面
		case LabelCheck(ctx, "登录-同意条款"):
			log.Info(ctx, "启动流程: 个人信息条款, 点击同意")
			LabelClick(ctx, "登录-同意条款")
			lastClick = time.Now()
		case LabelCheck(ctx, "角色选择-服务器"):
			// 游戏通常记住上次登录的角色, 直接点"游戏开始"
			if time.Since(lastClick) >= recoverClickGap {
				log.Info(ctx, "启动流程: 角色选择页, 点击游戏开始")
				LabelClick(ctx, "角色选择-游戏开始")
				lastClick = time.Now()
			}
		case LabelCheck(ctx, "登录-退出"), LabelCheck(ctx, "启动-适龄提示"):
			// 登录页: "点击开始"实测不点也会自动进入, 这里只做加速/兜底
			if time.Since(lastClick) >= recoverClickGap {
				log.Info(ctx, "启动流程: 登录/启动页, 点击开始")
				LabelClick(ctx, "登录-点击开始")
				lastClick = time.Now()
			}
		case LabelCheck(ctx, "通用-游戏结束-否", "通用-游戏结束-返回角色界面", "通用-游戏结束-是"):
			log.Info(ctx, "启动流程: 关闭退出确认框")
			LabelClick(ctx, "通用-游戏结束-否")
			lastClick = time.Now()
		default:
			// 启动画面/健康忠告/资源下载/平台信息/加载画面: 只需等待
			if time.Since(start) > 45*time.Second && time.Since(lastClick) >= 20*time.Second {
				log.Info(ctx, "启动流程: 长时间无进展, 兜底点击开始")
				LabelClick(ctx, "登录-点击开始")
				lastClick = time.Now()
			}
		}
		SleepCtx(ctx, recoverPoll)
	}
	log.Error(ctx, "启动流程异常", "reason", "超时未回到主界面", "cost", time.Since(start))
	return false
}
