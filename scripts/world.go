package scripts

import (
	"context"
	"fmt"
	"time"

	"maple-robot/ix"
	"maple-robot/log"
)

// Enter 进入角色
func Enter(ctx context.Context, index int) {

	page, pos := index/100, index%100

	log.Info(ctx, "角色选择")
	// 等待场景
	LabelWait(ctx, "角色选择-服务器", 30*time.Second)

	// 切换角色页 (加超时防止卡死)
	ddl := time.Now().Add(30 * time.Second)
	for !LabelCheck(ctx, fmt.Sprintf("角色选择-选中角色页%d", page)) {
		if ctx.Err() != nil || time.Now().After(ddl) {
			log.Warn(ctx, "角色选择翻页超时")
			return
		}
		LabelClick(ctx, "角色选择-下一页")
	}

	// 点击角色
	LabelClick(ctx, fmt.Sprintf("角色选择-%d号角色", pos))

	// 游戏开始
	LabelClick(ctx, "角色选择-游戏开始")

}

// entryCard 是每日首次登录/切换角色时可能弹出的卡片(日程管理/宠物促销)。
// 两张卡共用"今天不再显示"控件, 只是弹窗宽度不同导致勾框位置不一样。
type entryCard struct {
	name  string
	check ix.Position // 勾框内稳定采样点
	tap   ix.Position // 勾框中心
}

var entryCards = []entryCard{
	{"日程卡", ix.Position{X: 38, Y: 515}, ix.Position{X: 45, Y: 510}},
	{"宠物促销卡", ix.Position{X: 95, Y: 500}, ix.Position{X: 103, Y: 506}},
}

var cardUnchecked = ix.Color{R: 195, G: 198, B: 202}

// closeEntryOverlays 清掉进入角色时的遮挡: 每日卡片与自动战斗结算弹窗。
// 它们会盖住或压暗世界-电量, 不先关掉后面的绝对色判据必然超时。
// 返回是否识别并处理了一个遮挡。
func closeEntryOverlays(ctx context.Context) bool {
	for _, card := range entryCards {
		c := ix.GetPixel(card.check)
		switch {
		case c.Equals(ix.ColorButtonOrange):
			log.Info(ctx, "关闭每日卡片", "card", card.name, "state", "已勾选")
			Back(ctx) // ESC 与点叉等效, 两种卡片都实测有效
			return true
		case c.Equals(cardUnchecked):
			log.Info(ctx, "关闭每日卡片", "card", card.name, "state", "勾选今日不再显示")
			ix.Tap(card.tap)
			SleepCtx(ctx, 500*time.Millisecond)
			Back(ctx)
			return true
		}
	}
	if LabelCheck(ctx, "启动-自动战斗结果", "启动-自动战斗结果-确定") {
		log.Info(ctx, "关闭自动战斗结果弹窗")
		LabelClick(ctx, "启动-自动战斗结果-确定")
		return true
	}
	return false
}

func WaitEnter(ctx context.Context) {
	// 每天首次登录/切换角色会依次弹出日程卡、宠物促销卡, 还可能叠加自动战斗结算弹窗。
	// 卡片可能在加载画面之后才出现(实测切角色后约 20s), 所以边等世界界面边清障。
	ddl := time.Now().Add(30 * time.Second)
	for time.Now().Before(ddl) && ctx.Err() == nil {
		if LabelCheck(ctx, "世界-电量") {
			// 卡片可能比世界界面晚一两秒弹出, 再确认一次才放行
			SleepCtx(ctx, 2*time.Second)
			if LabelCheck(ctx, "世界-电量") {
				LabelClick(ctx, "世界-技能8")
				return
			}
			continue
		}
		closeEntryOverlays(ctx)
		SleepCtx(ctx, time.Second)
	}
	// 30s 仍未进入: 交给统一等待(含 60s 卡死宽限)
	LabelWait(ctx, "世界-电量", 30*time.Second)
	LabelClick(ctx, "世界-技能8")
}

func Exit(ctx context.Context) {
	ddl := time.Now().Add(30 * time.Second)
	for !LabelCheck(ctx, "通用-游戏结束-否", "通用-游戏结束-返回角色界面", "通用-游戏结束-是") {
		if ctx.Err() != nil || time.Now().After(ddl) {
			log.Warn(ctx, "退出游戏超时")
			return
		}
		Back(ctx)
	}
	LabelClick(ctx, "通用-游戏结束-返回角色界面")
}

// 返回世界
func BackWorld(ctx context.Context) {
	log.Info(ctx, "返回世界")
	for retry := 0; !LabelCheck(ctx, "世界-导航", "世界-电量"); retry++ {
		if ctx.Err() != nil {
			log.Debug(ctx, "返回世界中止(停止)")
			return
		}
		if retry >= 10 {
			log.Error(ctx, "返回世界超时", "retry", retry)
			return
		}
		Back(ctx)
	}
	SleepCtx(ctx, 2 * time.Second)
	if !LabelCheck(ctx, "世界-导航", "世界-电量") {
		BackWorld(ctx)
	}
}

// 返回
func Back(ctx context.Context) {
	ix.Key(ix.KeyCodeEscape)
	SleepCtx(ctx, 1500 * time.Millisecond)
}

func NextRole(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-更改角色")
	LabelWait(ctx, "更改角色-选择角色", 5*time.Second)
	SleepCtx(ctx, 3 * time.Second) // 等待面板动画完成
	switch {
	case LabelCheck(ctx, "更改角色-上左"):
		log.Info(ctx, "角色切换", "高亮", "上左", "点击", "上右")
		LabelClick(ctx, "更改角色-上右")
		LabelWaitClick(ctx, "更改角色-变更", 5*time.Second)
	case LabelCheck(ctx, "更改角色-上右"):
		log.Info(ctx, "角色切换", "高亮", "上右", "点击", "中左")
		LabelClick(ctx, "更改角色-中左")
		LabelWaitClick(ctx, "更改角色-变更", 5*time.Second)
	case LabelCheck(ctx, "更改角色-中左"):
		log.Info(ctx, "角色切换", "高亮", "中左", "点击", "中右")
		LabelClick(ctx, "更改角色-中右")
		LabelWaitClick(ctx, "更改角色-变更", 5*time.Second)
	case LabelCheck(ctx, "更改角色-中右"):
		log.Info(ctx, "角色切换", "高亮", "中右", "点击", "下左")
		LabelClick(ctx, "更改角色-下左")
		LabelWaitClick(ctx, "更改角色-变更", 5*time.Second)
	case LabelCheck(ctx, "更改角色-下左"):
		log.Info(ctx, "角色切换", "高亮", "下左", "点击", "下右")
		LabelClick(ctx, "更改角色-下右")
		LabelWaitClick(ctx, "更改角色-变更", 5*time.Second)
	default:
		log.Warn(ctx, "角色切换失败: 未检测到高亮位置", "颜色", ix.GetPixel(ix.Position{X: 360, Y: 180}))
	}
}

// 背包利用比率
func BackpackUtilizationRatio() float64 {
	empty := ix.Color{R: 161, G: 166, B: 173}
	x := 893
	for ; x >= 859; x-- {
		if !ix.GetPixel(ix.Position{X: int64(x), Y: 45}).Equals(empty) {
			break
		}
	}
	return float64(x-858+1) / 37.0
}

// 经验比率
func ExpRatio() float64 {
	full := ix.Color{R: 255, G: 168, B: 15}
	x := 0
	for ; x < 960; x++ {
		if !ix.GetPixel(ix.Position{X: int64(x), Y: 538}).Equals(full) {
			break
		}
	}
	return float64(x) / 960
}
