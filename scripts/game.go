package scripts

import (
	"context"
	"fmt"
	"strings"

	"maple-robot/config"
	"maple-robot/ix"
	"maple-robot/log"
	"strconv"
	"time"
)

func init() {
	config.ProvideTask("天空岛贸易", tkdmy)
	config.ProvideTask("材料副本", clfb)
	config.ProvideTask("精英副本", jyfb)
	config.ProvideTask("宝石副本", zcfb)
	config.ProvideTask("奈特的金字塔", ntdjzt)
	config.ProvideTask("武陵道场", wldc)
	config.ProvideTask("金钩海兵王", jghbw)
	config.ProvideTask("怪物乐园", gwly)
	config.ProvideTask("怪物乐园跳关", gwlytg)
	config.ProvideTask("自动战斗时间", zdzdsj)
	config.ProvideTask("公会签到", ghqd)
	config.ProvideTask("领取个人奖励", lqgrjl)
	config.ProvideTask("送人气", srq)
	config.ProvideTask("领取日常奖励", lqrcjl)
	config.ProvideTask("公会聊天", ghlt)
	config.ProvideTask("领取公会奖励", lqghjl)
	config.ProvideTask("委托佣兵", wtyb)
	config.ProvideTask("购买委托书", gmwts)
	config.ProvideTask("神秘河日常", smhrc)
	config.ProvideTask("神秘河副本", smhfb)
	config.ProvideTask("每日领主", mrlz)
	config.ProvideTask("分解装备", fjzb)
	config.ProvideTask("梦之操纵者", mzczy)
	config.ProvideTask("分享图片", fxtp)
}

// tkdmy 天空岛贸易
func tkdmy(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-贸易")
	LabelWaitClick(ctx, "天空岛贸易-前往获取战利品", 5*time.Second)
	if LabelColor(ctx, "天空岛贸易-入场").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "天空岛贸易-入场", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "天空岛贸易-入场", 5*time.Second)
	log.Info(ctx, "任务入场")
	LabelWait(ctx, "太初森林-今日", 5*time.Second)
	LabelClick(ctx, "太初森林-精灵")
	LabelWaitClick(ctx, "副本-退出", 5*time.Second)
	LabelWaitClick(ctx, "太初森林-退出确认", 5*time.Second)
	LabelWaitClick(ctx, "太初森林-结果确认", 5*time.Second)
	BackWorld(ctx)
}

// wldc 武陵道场
func wldc(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式5号")
	SleepCtx(ctx, 3*time.Second)
	LabelClick(ctx, "武陵道场-挑战武陵道场")
	if LabelColor(ctx, "武陵道场-入场").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "武陵道场-入场", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "武陵道场-入场", 5*time.Second)
	LabelWaitClick(ctx, "武陵道场-进入", 5*time.Second)
	log.Info(ctx, "任务入场")
	LabelWaitClick(ctx, "副本-退出", 15*time.Second)
	SleepCtx(ctx, 7*time.Second)
	LabelWaitClick(ctx, "武陵道场-退出", 5*time.Second)
	LabelWaitClick(ctx, "武陵道场-离开", 10*time.Second)
	BackWorld(ctx)
}

// zcfb 宝石副本
func zcfb(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式3号")
	LabelWait(ctx, "宝石副本-模式普通", 5*time.Second)
	if mode := config.GetTaskOptions(ctx, "模式"); mode == "特殊" {
		LabelClick(ctx, "宝石副本-模式特殊")
	}
	if difficulty := config.GetTaskOptions(ctx, "难度"); difficulty != "" {
		LabelClick(ctx, "宝石副本-"+difficulty)
	}
	if time.Now().Weekday() == time.Saturday || time.Now().Weekday() == time.Sunday {
		LabelClick(ctx, "宝石副本-星期五")
	}
	if LabelColor(ctx, "宝石副本-入场").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "宝石副本-入场", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "宝石副本-入场", 5*time.Second)
	LabelWaitClick(ctx, "宝石副本-入场-确定", 5*time.Second)
	LabelWait(ctx, "副本-退出", 15*time.Second)
	log.Info(ctx, "任务入场")
	LabelWaitClick(ctx, "宝石副本-副本结算-退出", 180*time.Second)
	BackWorld(ctx)
}

// jyfb 精英副本
func jyfb(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式2号")
	if LabelColor(ctx, "精英副本-快速入场").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "精英副本-快速入场", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWait(ctx, "精英副本-快速入场", 5*time.Second)

	mode := config.GetTaskOptions(ctx, "模式")
	if mode == "试炼" {
		LabelClick(ctx, "精英副本-试炼")
	}

	// 精英副本列表进入后会保留上次滚动位置，根据副本名决定 swipe 到顶还是到底
	fbName := config.GetTaskOptions(ctx, "副本名")
	switch fbName {
	case "巨型蜈蚣", "古代黑暗石巨人", "艾菲尼娅", "驮狼雪人", "阿勒玛":
		// 下方 5 个副本在列表底部，swipe 到底
		ix.Swipe(ix.Position{X: 100, Y: 520}, ix.Position{X: 100, Y: 120}, 1500)
	default:
		// 其余副本在列表顶部，swipe 到顶
		ix.Swipe(ix.Position{X: 100, Y: 120}, ix.Position{X: 100, Y: 520}, 1500)
	}
	SleepCtx(ctx, time.Second)

	if fbName != "" {
		LabelClick(ctx, "精英副本-"+fbName)
	}

	if mode == "试炼" {
		// 试炼模式：直接入场（无确认弹窗），只能单人
		if LabelColor(ctx, "精英副本-试炼-入场").Equals(ix.ColorButtonDisable) {
			log.Info(ctx, "任务放弃", "label", "精英副本-试炼-入场", "reason", "入场按钮不可用")
			BackWorld(ctx)
			return
		}
		LabelWaitClick(ctx, "精英副本-试炼-入场", 5*time.Second)
		log.Info(ctx, "任务入场")
		// 等待结算页出现后点"离开"
		LabelWaitClick(ctx, "精英副本-试炼-结算-离开", 6*time.Minute)
	} else {
		// 普通模式：快速组队 + 入场确认
		if LabelColor(ctx, "精英副本-快速入场").Equals(ix.ColorButtonDisable) {
			log.Info(ctx, "任务放弃", "label", "精英副本-快速入场", "reason", "入场按钮不可用")
			BackWorld(ctx)
			return
		}
		LabelWaitClick(ctx, "精英副本-快速入场", 5*time.Second)
		LabelWaitClick(ctx, "精英副本-入场-确定", 5*time.Second)
		LabelWait(ctx, "副本-退出", 60*time.Second)
		LabelWait(ctx, "副本-麦克风", 15*time.Second)
		log.Info(ctx, "任务入场")
		LabelWaitClick(ctx, "精英副本-副本结算-离开", 180*time.Second)
	}
	BackWorld(ctx)
}

// clfb 材料副本
func clfb(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式1号")
	if LabelColor(ctx, "材料副本-入场").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "材料副本-入场", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWait(ctx, "材料副本-入场", 5*time.Second)

	if fbName := config.GetTaskOptions(ctx, "副本名"); fbName != "" {
		LabelClick(ctx, "材料副本-"+fbName)
	}
	LabelClick(ctx, "材料副本-入场")
	LabelWaitClick(ctx, "材料副本-入场-确定", 5*time.Second)

	if flag := config.GetTaskOptions(ctx, "全部解除"); flag != "" {
		LabelWaitClick(ctx, "材料副本-进入副本-全部解除", 5*time.Second)
	}
	LabelWaitClick(ctx, "材料副本-进入副本-确定", 5*time.Second)
	LabelWait(ctx, "副本-退出", 15*time.Second)
	log.Info(ctx, "任务入场")
	LabelWaitClick(ctx, "材料副本-副本结算-退出", 300*time.Second)
	BackWorld(ctx)
}

// ntdjzt 奈特的金字塔
func ntdjzt(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式4号")
	if LabelColor(ctx, "奈特的金字塔-快速组队").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "奈特的金字塔-快速组队", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "奈特的金字塔-快速组队", 5*time.Second)
	LabelWaitClick(ctx, "奈特的金字塔-快速组队-入场确定", 5*time.Second)
	LabelWait(ctx, "副本-退出", 60*time.Second)
	LabelWait(ctx, "副本-麦克风", 30*time.Second)
	log.Info(ctx, "任务入场")
	LabelWaitClick(ctx, "奈特的金字塔-副本结算-离开", 180*time.Second)
	BackWorld(ctx)
}

// jghbw 金钩海兵王
func jghbw(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式6号")
	if LabelColor(ctx, "金钩海兵王-快速组队").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "金钩海兵王-快速组队", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "金钩海兵王-快速组队", 5*time.Second)
	LabelWaitClick(ctx, "金钩海兵王-快速组队-入场确认", 5*time.Second)
	LabelWait(ctx, "副本-退出", 60*time.Second)
	log.Info(ctx, "任务入场")
	LabelWaitClick(ctx, "金钩海兵王-副本结算-离开", 120*time.Second)
	BackWorld(ctx)
}

// gwly 怪物乐园
func gwly(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")

	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式7号")
	buff := config.GetTaskOptions(ctx, "经验增益")
	if LabelColor(ctx, "怪物乐园-入场").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "怪物乐园-入场", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "怪物乐园-入场", 5*time.Second)
	LabelWaitClick(ctx, "怪物乐园-入场-票券确认", 5*time.Second)
	if buff != "" && LabelCheck(ctx, "怪物乐园-入场-经验增益") {
		LabelClick(ctx, "怪物乐园-入场-经验增益")
	}
	LabelWaitClick(ctx, "怪物乐园-入场-入场", 5*time.Second)
	LabelWait(ctx, "副本-退出", 10*time.Second)
	log.Info(ctx, "任务入场")

	extraBonus := config.GetTaskOptions(ctx, "追加奖励")
	if extraBonus != "" {
		LabelWaitClick(ctx, "怪物乐园-副本结算-追加奖励", 360*time.Second)
		LabelWaitClick(ctx, "怪物乐园-副本结算-追加奖励-确定", 5*time.Second)
		SleepCtx(ctx, 2*time.Second)
		LabelWaitClick(ctx, "怪物乐园-副本结算-退出", 5*time.Second)
	} else {
		LabelWaitClick(ctx, "怪物乐园-副本结算-退出", 600*time.Second)
	}

	BackWorld(ctx)
}

// gwlytg 怪物乐园跳关
func gwlytg(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	// excludeList := strings.Split(config.GetTaskOptions(ctx, "跳关排除列表"), ",")

	pos := config.GetTaskOptions(ctx, "标签位置")
	stage := config.GetTaskOptions(ctx, "关卡")

	LabelWaitClick(ctx, "日常-进度", 5*time.Second)
	LabelWait(ctx, "日常-进度-关闭", 5*time.Second)
	ix.Swipe(ix.Position{X: 579, Y: 481}, ix.Position{X: 579, Y: 50}, 1500)
	SleepCtx(ctx, time.Second)
	LabelWaitClick(ctx, "日常-进度-"+pos, 5*time.Second)
	LabelWait(ctx, "日常-进度-怪物乐园跳关-标题", 5*time.Second)

	if LabelCheck(ctx, "日常-进度-怪物乐园跳关-跳过战斗(券)") {
		LabelClick(ctx, "日常-进度-怪物乐园跳关-跳过战斗(券)")
		if LabelColor(ctx, "日常-进度-怪物乐园跳关-入场确认").Equals(ix.ColorButtonDisable) {
			log.Info(ctx, "任务放弃", "label", "日常-进度-怪物乐园跳关-入场确认", "reason", "入场按钮不可用")
			BackWorld(ctx)
			return
		}
		LabelWaitClick(ctx, "日常-进度-怪物乐园跳关-入场确认", 5*time.Second)
		log.Info(ctx, "任务入场")
		LabelWaitClick(ctx, "日常-进度-怪物乐园跳关-结算确认", 5*time.Second)
	} else if LabelCheck(ctx, "日常-进度-怪物乐园跳关-跳过战斗") {
		if stage != "" {
			LabelClick(ctx, "日常-进度-怪物乐园跳关-"+stage)
		}
		LabelClick(ctx, "日常-进度-怪物乐园跳关-跳过战斗")
		if LabelColor(ctx, "日常-进度-怪物乐园跳关-入场确认").Equals(ix.ColorButtonDisable) {
			log.Info(ctx, "任务放弃", "label", "日常-进度-怪物乐园跳关-入场确认", "reason", "入场按钮不可用")
			BackWorld(ctx)
			return
		}
		LabelWaitClick(ctx, "日常-进度-怪物乐园跳关-入场确认", 5*time.Second)
		log.Info(ctx, "任务入场")
		LabelWaitClick(ctx, "日常-进度-怪物乐园跳关-结算确认", 5*time.Second)
	}

	BackWorld(ctx)
}

// zdzdsj 自动战斗时间
func zdzdsj(ctx context.Context) {
	LabelClick(ctx, "世界-自动战斗")
	LabelClick(ctx, "自动战斗-使用")
	log.Info(ctx, "任务入场")
	// LabelClick(ctx, "自动战斗-关闭")
	BackWorld(ctx)
}

// ghqd 公会签到
func ghqd(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-公会")
	LabelWait(ctx, "公会-领地树", 5*time.Second)

	if flag := config.GetTaskOptions(ctx, "领地树祝福"); flag != "NO" {
		LabelClick(ctx, "公会-领地树")
		LabelWait(ctx, "公会-领地树-祝福领取取消", 5*time.Second)
		LabelClick(ctx, "公会-领地树-祝福领取确定")
		LabelClick(ctx, "公会-领地树-祝福领取取消")
	}

	// LabelClick(ctx, "公会-领取")
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// lqgrjl 领取个人奖励
func lqgrjl(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-邮箱", 5*time.Second)
	LabelWait(ctx, "邮箱-通用", 5*time.Second)
	LabelClick(ctx, "邮箱-个人")
	LabelClick(ctx, "邮箱-全部领取")
	LabelClick(ctx, "邮箱-全部领取-确定")
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// srq 送人气
func srq(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-社交")
	LabelWaitClick(ctx, "社交-微信好友", 5*time.Second)
	LabelWait(ctx, "社交-微信好友-背景", 5*time.Second)
	LabelClick(ctx, "社交-微信好友-战斗力")
	LabelWaitClick(ctx, "社交-微信好友-送人气给4号", 5*time.Second)
	LabelClick(ctx, "社交-送人气")
	LabelClick(ctx, "社交-送人气确定")
	LabelClick(ctx, "社交-送人气不提醒")
	log.Info(ctx, "任务入场")
	// LabelClick(ctx, "社交-送人气关闭")
	BackWorld(ctx)
}

// lqrcjl 领取日常奖励
func lqrcjl(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	ddl := time.Now().Add(30 * time.Second)
	for LabelCheck(ctx, "世界-领取日常") {
		if ctx.Err() != nil || time.Now().After(ddl) {
			break
		}
		LabelClick(ctx, "世界-领取日常")
		log.Info(ctx, "领取日常奖励")
		BackWorld(ctx)
	}
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// ghlt 公会聊天
func ghlt(ctx context.Context) {
	LabelClick(ctx, "世界-聊天栏")
	LabelWaitClick(ctx, "聊天栏-公会", 5*time.Second)
	LabelWaitClick(ctx, "聊天栏-表情", 5*time.Second)
	LabelWaitClick(ctx, "聊天栏-表情-害羞", 5*time.Second)
	LabelWaitClick(ctx, "聊天栏-发送", 5*time.Second)
	LabelClick(ctx, "聊天栏-发送")
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// lqghjl 领取公会奖励
func lqghjl(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-公会")
	LabelClick(ctx, "公会-公会任务")
	LabelClick(ctx, "公会-公会任务-每日任务")
	LabelClick(ctx, "公会-公会任务-全部领取")
	if time.Now().Weekday() == time.Saturday || time.Now().Weekday() == time.Sunday {
		LabelClick(ctx, "公会-公会任务-每周任务")
		LabelClick(ctx, "公会-公会任务-全部领取")
	}
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// 委托佣兵
func wtyb(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-委托")
	if LabelColor(ctx, "委托-切换").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "委托-切换", "reason", "入口按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWait(ctx, "委托-切换", 5*time.Second)
	maxChange, _ := strconv.ParseInt(config.GetTaskOptions(ctx, "最大切换"), 10, 64)
	maxChange = min(max(maxChange, 0), 5)
	maxAccept, _ := strconv.ParseInt(config.GetTaskOptions(ctx, "最大接受"), 10, 64)
	maxAccept = min(max(maxAccept, 1), 3)

	// 接受委托
	change, pos := 0, 1
	wddl := time.Now().Add(60 * time.Second)
	for LabelColor(ctx, fmt.Sprintf("委托-接受%d号位", maxAccept)).Equals(ix.ColorMissionEmpty) {
		if ctx.Err() != nil || time.Now().After(wddl) {
			break
		}
		if LabelColor(ctx, fmt.Sprintf("委托-发布%d号位", pos)).Equals(ix.ColorMissionHard) {
			LabelClick(ctx, fmt.Sprintf("委托-发布%d号位", pos))
			LabelWaitClick(ctx, "委托-发布接受", 5*time.Second)
			continue
		}
		pos++
		// 判定完成一页
		if pos > 5 {
			if change < int(maxChange) {
				LabelClick(ctx, "委托-切换")
				change++
				pos = 1
			} else {
				break
			}
		}
	}
	// 委托雇佣
	for accept := 1; accept <= int(maxAccept); accept++ {
		mission := fmt.Sprintf("委托-接受%d号位", accept)
		if LabelColor(ctx, mission).Equals(ix.ColorMissionExist) {
			LabelClick(ctx, mission)
			if LabelCheck(ctx, "委托-接受佣兵团") {
				LabelClick(ctx, "委托-接受佣兵团")
				// LabelWaitClick(ctx, "委托-领取奖励", 5*time.Second)
				// 服务器活动期间会弹出"立即完成委托"确认框, 直接点击确认两次
				// (截图缓存可能未及时更新到弹窗, 故不做 LabelCheck; 无弹窗时点到空处无影响)
				LabelClick(ctx, "委托-立即完成-确定")
				LabelClick(ctx, "委托-立即完成-确定")
				LabelClick(ctx, "委托-接受1号位")
			}
		}
	}

	if LabelCheck(ctx, "委托-福利") {
		LabelClick(ctx, "委托-福利")
		LabelWaitClick(ctx, "委托-福利-购买", 5*time.Second)
	}
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// gmwts 购买委托书
func gmwts(ctx context.Context) {
	list := config.GetTaskOptions(ctx, "商品列表")
	if list == "" {
		return
	}
	goods := strings.Split(list, ",")
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-商店")

	for _, good := range goods {
		LabelWaitClick(ctx, "商店-收藏-"+good, 5*time.Second)
		LabelWait(ctx, "商店-商品详情-收藏图标", 5*time.Second)
		if LabelColor(ctx, "商店-商品详情-购买").Equals(ix.ColorButtonOrange) {
			LabelClick(ctx, "商店-商品详情-购买")
			LabelWaitClick(ctx, "商店-购买道具-购买", 5*time.Second)
		} else {
			LabelClick(ctx, "商店-商品详情-关闭")
		}
	}

	BackWorld(ctx)
}

// smhrc 神秘河日常
func smhrc(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-任务")
	LabelWait(ctx, "任务-设定", 5*time.Second)
	LabelClick(ctx, "任务-每日任务")
	LabelWaitClick(ctx, "任务-进行", 5*time.Second)
	LabelWait(ctx, "任务-进行-立即完成", 5*time.Second)
	// 勾选地区: 200级1个, 205级2个, 210级3个; 游戏会保留上次选择, 升级后不会自动补选
	areas := 1
	if v := config.GetTaskOptions(ctx, "地区数"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			areas = n
		}
	}
	for i := 1; i <= areas; i++ {
		if name := fmt.Sprintf("任务-进行-地区%d号", i); !LabelColor(ctx, name).Equals(ix.ColorButtonYellow) {
			LabelClick(ctx, name)
		}
	}
	log.Info(ctx, "任务入场")
	LabelWaitClick(ctx, "任务-进行-立即完成", 5*time.Second)
	BackWorld(ctx)
}

// 神秘河副本
func smhfb(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式8号")
	// 副本名可选, 不填则直接快速组队
	fbName := config.GetTaskOptions(ctx, "副本名")
	if fbName != "" {
		// 安哈因防御战在列表第5位, 需先向左滑动才能看到
		if fbName == "安哈因防御战" {
			ix.Swipe(ix.Position{X: 900, Y: 120}, ix.Position{X: 420, Y: 120}, 500)
			SleepCtx(ctx, time.Second)
		}
		LabelClick(ctx, "神秘河副本-"+fbName)
		SleepCtx(ctx, time.Second)
	}
	if LabelColor(ctx, "神秘河副本-快速组队").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "神秘河副本-快速组队", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "神秘河副本-快速组队", 5*time.Second)
	LabelWaitClick(ctx, "神秘河副本-快速组队-入场确认", 5*time.Second)
	LabelWait(ctx, "副本-退出", 120*time.Second)
	log.Info(ctx, "任务入场")
	// 午夜追踪者结算界面的退出按钮位置不同
	quit := "神秘河副本-副本结算-退出"
	if fbName == "午夜追踪者" {
		quit = "神秘河副本-副本结算-退出2"
	}
	LabelWaitClick(ctx, quit, 300*time.Second)
	BackWorld(ctx)
}

// 每日领主
// 支持配置多个副本（逗号分隔），按顺序依次挑战，最后批量快速通关
func mrlz(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	LabelClick(ctx, "日常-简化模式9号")
	LabelWait(ctx, "每日领主-教程", 5*time.Second)

	// 副本名支持逗号分隔: "班雷昂,暗黑龙王"
	fbList := strings.Split(config.GetTaskOptions(ctx, "副本名"), ",")
	for _, fbName := range fbList {
		if fbName == "" {
			continue
		}
		log.Info(ctx, "每日领主挑战", "副本", fbName)
		LabelClick(ctx, "每日领主-"+fbName)
		SleepCtx(ctx, time.Second)
		ix.Swipe(ix.Position{X: 205, Y: 109}, ix.Position{X: 205, Y: 419}, 1500)
		SleepCtx(ctx, 2*time.Second)
		pos, ok := ix.FindPixelInColumn(205, ix.Color{R: 82, G: 32, B: 18}, 5)
		if ok {
			log.Info(ctx, "查找像素", "pos", pos)
			ix.Tap(pos)
		} else {
			log.Info(ctx, "查找像素", "未找到")
		}
		if LabelColor(ctx, "每日领主-入场").Equals(ix.ColorButtonDisable) {
			log.Info(ctx, "任务放弃", "label", "每日领主-入场", "reason", "入场按钮不可用")
			BackWorld(ctx)
			return
		}
		LabelWaitClick(ctx, "每日领主-入场", time.Second)
		if LabelCheck(ctx, "每日领主-跳过确定") {
			LabelClick(ctx, "每日领主-跳过确定-确定")
		}
		LabelWait(ctx, "副本-退出", 60*time.Second)
		LabelWaitClick(ctx, "每日领主-副本-返回菜单", 120*time.Second)
		// 等待返回每日领主主界面
		LabelWait(ctx, "每日领主-批量快速通关", 5*time.Second)
	}

	LabelClick(ctx, "每日领主-批量快速通关")
	if LabelColor(ctx, "每日领主-批量快速通关-快速通关").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "每日领主-批量快速通关-快速通关", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "每日领主-批量快速通关-快速通关", 5*time.Second)
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// fjzb 分解装备
func fjzb(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	// 打开包裹
	LabelWaitClick(ctx, "世界-包裹", 5*time.Second)
	// 进入分解装备界面
	SleepCtx(ctx, 2*time.Second)
	LabelClick(ctx, "包裹-分解")
	// 点击分解装备
	SleepCtx(ctx, 2*time.Second)
	LabelClick(ctx, "包裹-分解装备")
	// 确认分解
	SleepCtx(ctx, 2*time.Second)
	LabelClick(ctx, "包裹-分解确认-确定")
	// 勾选"分解神器内装备"后会多弹一个"分解注意"框(确定按钮在 540,400),
	// 不点掉它分解不会执行, 后续点击只会落在遮罩上
	SleepCtx(ctx, 2*time.Second)
	if LabelCheck(ctx, "包裹-分解注意-确定") {
		log.Info(ctx, "分解注意提示", "reason", "包含神器以上或已成长装备")
		LabelClick(ctx, "包裹-分解注意-确定")
		SleepCtx(ctx, 2*time.Second)
	}
	// 分解完成
	LabelClick(ctx, "包裹-分解完成-确定")
	log.Info(ctx, "任务入场")
	BackWorld(ctx)
}

// mzczy 梦之操纵者
func mzczy(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-日常")
	LabelWait(ctx, "日常-进度", 5*time.Second)
	// 第10号位置
	LabelClick(ctx, "日常-简化模式10号")
	// 入场
	if LabelColor(ctx, "梦之操纵者-入场").Equals(ix.ColorButtonDisable) {
		log.Info(ctx, "任务放弃", "label", "梦之操纵者-入场", "reason", "入场按钮不可用")
		BackWorld(ctx)
		return
	}
	LabelWaitClick(ctx, "梦之操纵者-入场", 5*time.Second)
	log.Info(ctx, "任务入场")
	// 入场后立即退出
	LabelWaitClick(ctx, "副本-退出", 10*time.Second)
	LabelWaitClick(ctx, "梦之操纵者-离开", 5*time.Second)
	BackWorld(ctx)
}

// fxtp 分享图片
func fxtp(ctx context.Context) {
	LabelWait(ctx, "世界-电量", 5*time.Second)
	LabelWaitClick(ctx, "世界-导航", 5*time.Second)
	LabelWait(ctx, "导航-关闭", 5*time.Second)
	LabelClick(ctx, "导航-成长")
	LabelWaitClick(ctx, "成长-分享图片奖励", 5*time.Second)
	// 点最上面"拜访明珠港"的分享
	LabelWaitClick(ctx, "分享图片-分享", 5*time.Second)
	// 点微信图标
	LabelWaitClick(ctx, "分享图片-微信", 5*time.Second)
	log.Info(ctx, "任务入场")
	// 唤起微信后 ESC 退出并返回世界
	Back(ctx)
	Back(ctx)
	BackWorld(ctx)
}
