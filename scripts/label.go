package scripts

import (
	"context"
	"time"

	"maple-robot/ix"
	"maple-robot/log"
)

type Label struct {
	Position   ix.Position
	Color      ix.Color
	ClickDelay time.Duration
}

var labels = map[string]*Label{
	// 世界
	"世界-导航":   {ix.Position{X: 939, Y: 19}, ix.Color{R: 255, G: 255, B: 255}, time.Second},
	"世界-经验条":  {ix.Position{X: 2, Y: 538}, ix.Color{R: 254, G: 167, B: 14}, 0},
	"世界-电量":   {ix.Position{X: 204, Y: 528}, ix.Color{R: 122, G: 195, B: 0}, 0},
	"世界-技能8":  {ix.Position{X: 820, Y: 500}, ix.Color{}, time.Second},
	"世界-自动战斗": {ix.Position{X: 316, Y: 495}, ix.Color{}, time.Second},
	"世界-聊天栏":  {ix.Position{X: 475, Y: 520}, ix.Color{}, 2 * time.Second},
	// 世界自定义标签
	"世界-邮箱": {ix.Position{X: 786, Y: 27}, ix.ColorWhite, 3 * time.Second},
	"世界-日常": {ix.Position{X: 742, Y: 27}, ix.ColorWhite, 3 * time.Second},
	"世界-包裹": {ix.Position{X: 876, Y: 22}, ix.ColorWhite, 3 * time.Second},
	// "世界-角色": {ix.Position{X: 695, Y: 24}, ix.ColorWhite, 3 * time.Second},
	// "世界-商店": {ix.Position{X: 654, Y: 22}, ix.ColorWhite, 3 * time.Second},
	// "世界-公会": {ix.Position{X: 607, Y: 30}, ix.ColorWhite, 6 * time.Second},
	// "世界-社交": {ix.Position{X: 561, Y: 29}, ix.ColorWhite, 3 * time.Second},
	// "世界-贸易": {ix.Position{X: 516, Y: 36}, ix.ColorWhite, 3 * time.Second},
	// "世界-委托": {ix.Position{X: 470, Y: 15}, ix.ColorWhite, 3 * time.Second},
	"世界-领取日常": {ix.Position{X: 610, Y: 300}, ix.ColorButtonBlue, 2 * time.Second},

	"聊天栏-公会":    {ix.Position{X: 24, Y: 120}, ix.Color{R: 11, G: 13, B: 17}, time.Second},
	"聊天栏-表情":    {ix.Position{X: 284, Y: 506}, ix.ColorWhite, time.Second},
	"聊天栏-表情-害羞": {ix.Position{X: 745, Y: 95}, ix.Color{R: 255, G: 219, B: 85}, time.Second},
	"聊天栏-发送":    {ix.Position{X: 351, Y: 507}, ix.ColorButtonGray, time.Second},

	// 启动 / 登录 (卡死恢复流程使用, 坐标与颜色取自实际重启截图)
	"启动-适龄提示": {ix.Position{X: 880, Y: 410}, ix.Color{R: 255, G: 181, B: 64}, 0},
	"登录-退出":   {ix.Position{X: 890, Y: 35}, ix.Color{R: 112, G: 112, B: 112}, 0},
	// 重启后可能弹出条款同意框, 或登录态丢失停在微信/QQ 授权页
	"登录-同意条款": {ix.Position{X: 560, Y: 417}, ix.ColorButtonOrange, time.Second},
	"登录-需要授权": {ix.Position{X: 415, Y: 423}, ix.Color{R: 1, G: 201, B: 115}, 0},
	// 重启后自动补弹的自动战斗结算窗: 半透明遮罩会把背景像素压暗约 70%
	"启动-自动战斗结果":    {ix.Position{X: 470, Y: 50}, ix.ColorTitleGray, 0},
	"启动-自动战斗结果-确定": {ix.Position{X: 592, Y: 485}, ix.ColorButtonOrange, time.Second},
	// 只用于点击, Color{} 不参与 LabelCheck
	"登录-点击开始": {ix.Position{X: 480, Y: 330}, ix.Color{}, 2 * time.Second},

	"通用-关闭":          {ix.Position{X: 931, Y: 31}, ix.Color{}, time.Second},
	"通用-游戏结束-否":      {ix.Position{X: 333, Y: 385}, ix.ColorButtonBlue, time.Second},
	"通用-游戏结束-返回角色界面": {ix.Position{X: 478, Y: 385}, ix.ColorButtonBlue, time.Second},
	"通用-游戏结束-是":      {ix.Position{X: 628, Y: 385}, ix.ColorButtonOrange, time.Second},

	// 副本
	"副本-麦克风": {ix.Position{X: 874, Y: 204}, ix.ColorWhite, time.Second},
	"副本-统计":  {ix.Position{X: 821, Y: 216}, ix.ColorWhite, time.Second},
	"副本-退出":  {ix.Position{X: 930, Y: 214}, ix.ColorButtonExitDungeon, time.Second},

	// 导航
	"导航-枫小喵":  {ix.Position{X: 707, Y: 501}, ix.Color{R: 253, G: 234, B: 216}, time.Second},
	"导航-公会":   {ix.Position{X: 645, Y: 230}, ix.Color{}, 3 * time.Second},
	"导航-成长":   {ix.Position{X: 820, Y: 90}, ix.Color{}, 3 * time.Second},
	"导航-任务":   {ix.Position{X: 730, Y: 70}, ix.Color{}, 3 * time.Second},
	"导航-日常":   {ix.Position{X: 860, Y: 230}, ix.Color{}, 3 * time.Second},
	"导航-社交":   {ix.Position{X: 732, Y: 467}, ix.Color{}, 3 * time.Second},
	"导航-邮箱":   {ix.Position{X: 794, Y: 16}, ix.Color{}, 3 * time.Second},
	"导航-商店":   {ix.Position{X: 814, Y: 277}, ix.Color{}, 3 * time.Second},
	"导航-关闭":   {ix.Position{X: 925, Y: 22}, ix.ColorWhite, 3 * time.Second},
	"导航-更改角色": {ix.Position{X: 881, Y: 494}, ix.ColorWhite, time.Second},
	// "导航-角色训练场": {ix.Position{X: 815, Y: 424}, ix.Color{}, 3 * time.Second},
	"导航-贸易": {ix.Position{X: 900, Y: 424}, ix.Color{}, 3 * time.Second},
	"导航-委托": {ix.Position{X: 815, Y: 353}, ix.Color{}, 3 * time.Second},

	// 成长

	"成长-标题":        {ix.Position{X: 75, Y: 32}, ix.ColorTitleGray, time.Second},
	"成长-每日任务":      {ix.Position{X: 80, Y: 100}, ix.Color{}, time.Second},
	"成长-每周任务":      {ix.Position{X: 80, Y: 160}, ix.Color{}, time.Second},
	"成长-每日任务-全部领取": {ix.Position{X: 880, Y: 500}, ix.ColorButtonOrange, 3 * time.Second},
	"成长-每周任务-全部领取": {ix.Position{X: 880, Y: 500}, ix.ColorButtonOrange, 3 * time.Second},
	"成长-领取确认":      {ix.Position{X: 560, Y: 360}, ix.ColorButtonOrange, 2 * time.Second},
	"成长-领取确认2":     {ix.Position{X: 560, Y: 429}, ix.ColorButtonOrange, 2 * time.Second},
	"成长-分享图片奖励":    {ix.Position{X: 80, Y: 513}, ix.Color{R: 43, G: 54, B: 70}, time.Second},

	// 分享图片
	"分享图片-分享": {ix.Position{X: 865, Y: 165}, ix.ColorButtonOrange, time.Second},
	"分享图片-微信": {ix.Position{X: 780, Y: 514}, ix.Color{R: 5, G: 198, B: 98}, time.Second},

	// 日常
	"日常-进度":                {ix.Position{X: 706, Y: 93}, ix.ColorButtonGray, time.Second},
	"日常-寻找队伍":              {ix.Position{X: 853, Y: 91}, ix.ColorButtonOrange, time.Second},
	"日常-进度-金币":             {ix.Position{X: 716, Y: 138}, ix.Color{R: 255, G: 232, B: 70}, time.Second},
	"日常-进度-关闭":             {ix.Position{X: 877, Y: 139}, ix.ColorWhite, time.Second},
	"日常-进度-倒数3号":           {ix.Position{X: 798, Y: 400}, ix.Color{R: 255, G: 123, B: 80}, time.Second},
	"日常-进度-倒数2号":           {ix.Position{X: 798, Y: 436}, ix.Color{R: 255, G: 123, B: 80}, time.Second},
	"日常-进度-倒数1号":           {ix.Position{X: 798, Y: 472}, ix.Color{R: 255, G: 123, B: 80}, time.Second},
	"日常-进度-怪物乐园跳关-标题":      {ix.Position{X: 161, Y: 68}, ix.ColorTitleGray, time.Second},
	"日常-进度-怪物乐园跳关-隐匿痕迹":    {ix.Position{X: 200, Y: 250}, ix.Color{R: 187, G: 194, B: 202}, time.Second},
	"日常-进度-怪物乐园跳关-大木林":     {ix.Position{X: 400, Y: 250}, ix.Color{R: 187, G: 194, B: 202}, time.Second},
	"日常-进度-怪物乐园跳关-小蘑菇丛林":   {ix.Position{X: 600, Y: 250}, ix.Color{R: 187, G: 194, B: 202}, time.Second},
	"日常-进度-怪物乐园跳关-停止施工的工地": {ix.Position{X: 200, Y: 310}, ix.Color{R: 187, G: 194, B: 202}, time.Second},
	"日常-进度-怪物乐园跳关-怪物乐园沙滩":  {ix.Position{X: 400, Y: 310}, ix.Color{R: 187, G: 194, B: 202}, time.Second},
	"日常-进度-怪物乐园跳关-跳过战斗":    {ix.Position{X: 440, Y: 460}, ix.ColorButtonOrange, time.Second},
	"日常-进度-怪物乐园跳关-跳过战斗(券)": {ix.Position{X: 520, Y: 460}, ix.ColorButtonOrange, time.Second},
	"日常-进度-怪物乐园跳关-入场确认":    {ix.Position{X: 540, Y: 400}, ix.ColorButtonOrange, 2 * time.Second},
	"日常-进度-怪物乐园跳关-结算确认":    {ix.Position{X: 430, Y: 430}, ix.ColorButtonBlue, time.Second},

	// 材料，精英，周常，金字塔，武陵，金钩，怪物，神秘河周常
	"日常-简化模式1号":  {ix.Position{X: 93, Y: 235}, ix.Color{}, time.Second},
	"日常-简化模式2号":  {ix.Position{X: 93, Y: 438}, ix.Color{}, time.Second},
	"日常-简化模式3号":  {ix.Position{X: 260, Y: 235}, ix.Color{}, time.Second},
	"日常-简化模式4号":  {ix.Position{X: 260, Y: 438}, ix.Color{}, time.Second},
	"日常-简化模式5号":  {ix.Position{X: 427, Y: 235}, ix.Color{}, time.Second},
	"日常-简化模式6号":  {ix.Position{X: 427, Y: 438}, ix.Color{}, time.Second},
	"日常-简化模式7号":  {ix.Position{X: 594, Y: 235}, ix.Color{}, time.Second},
	"日常-简化模式8号":  {ix.Position{X: 594, Y: 438}, ix.Color{}, time.Second},
	"日常-简化模式9号":  {ix.Position{X: 761, Y: 235}, ix.Color{}, time.Second},
	"日常-简化模式10号": {ix.Position{X: 761, Y: 438}, ix.Color{}, time.Second},
	"日常-简化模式11号": {ix.Position{X: 928, Y: 235}, ix.Color{}, time.Second},
	"日常-简化模式12号": {ix.Position{X: 928, Y: 438}, ix.Color{}, time.Second},

	// 公会
	"公会-领取":         {ix.Position{X: 862, Y: 92}, ix.Color{}, 2 * time.Second},
	"公会-举报":         {ix.Position{X: 456, Y: 80}, ix.Color{R: 188, G: 60, B: 87}, 0},
	"公会-领地树":        {ix.Position{X: 501, Y: 511}, ix.Color{R: 194, G: 205, B: 216}, time.Second},
	"公会-领地树-祝福领取确定": {ix.Position{X: 555, Y: 455}, ix.ColorButtonOrange, time.Second},
	"公会-领地树-祝福领取取消": {ix.Position{X: 326, Y: 455}, ix.ColorButtonBlue, time.Second},
	"公会-公会任务":       {ix.Position{X: 100, Y: 370}, ix.Color{R: 43, G: 54, B: 70}, time.Second},
	"公会-公会任务-每日任务":  {ix.Position{X: 216, Y: 92}, ix.Color{}, time.Second},
	"公会-公会任务-每周任务":  {ix.Position{X: 370, Y: 92}, ix.Color{}, time.Second},
	"公会-公会任务-全部领取":  {ix.Position{X: 830, Y: 510}, ix.ColorButtonOrange, 2 * time.Second},

	// 任务
	"任务-设定":      {ix.Position{X: 167, Y: 514}, ix.ColorButtonGray, 2 * time.Second},
	"任务-所有任务":    {ix.Position{X: 57, Y: 97}, ix.Color{}, 2 * time.Second},
	"任务-玩法任务":    {ix.Position{X: 57, Y: 169}, ix.Color{}, 2 * time.Second},
	"任务-每日任务":    {ix.Position{X: 57, Y: 232}, ix.Color{}, 2 * time.Second},
	"任务-放弃":      {ix.Position{X: 675, Y: 500}, ix.ColorButtonBlue, 2 * time.Second},
	"任务-进行":      {ix.Position{X: 815, Y: 500}, ix.ColorButtonOrange, 2 * time.Second},
	"任务-进行-立即完成": {ix.Position{X: 280, Y: 415}, ix.ColorButtonOrange, 2 * time.Second},
	// 神秘河每日任务: 地区列表 (选中为黄色, 未选中为白色)
	"任务-进行-地区1号": {ix.Position{X: 330, Y: 267}, ix.ColorButtonYellow, 500 * time.Millisecond},
	"任务-进行-地区2号": {ix.Position{X: 330, Y: 316}, ix.ColorButtonYellow, 500 * time.Millisecond},
	"任务-进行-地区3号": {ix.Position{X: 330, Y: 363}, ix.ColorButtonYellow, 500 * time.Millisecond},

	// 邮箱
	"邮箱-通用": {ix.Position{X: 143, Y: 101}, ix.Color{R: 238, G: 117, B: 70}, time.Second},
	"邮箱-个人": {ix.Position{X: 328, Y: 98}, ix.Color{}, time.Second},
	// "邮箱-今天不再显示":  {ix.Position{X: 560, Y: 350}, ix.Color{}, time.Second},
	// "邮箱-未领取确认":   {ix.Position{X: 480, Y: 400}, ix.Color{}, time.Second},
	"邮箱-全部领取":    {ix.Position{X: 472, Y: 491}, ix.ColorButtonOrange, 3 * time.Second},
	"邮箱-全部领取-确定": {ix.Position{X: 480, Y: 400}, ix.ColorButtonOrange, time.Second},

	// 社交
	"社交-微信好友":        {ix.Position{X: 650, Y: 90}, ix.Color{R: 132, G: 222, B: 66}, 3 * time.Second},
	"社交-微信好友-背景":     {ix.Position{X: 151, Y: 198}, ix.ColorWhite, time.Second},
	"社交-微信好友-战斗力":    {ix.Position{X: 733, Y: 133}, ix.Color{}, 2 * time.Second},
	"社交-微信好友-送人气给3号": {ix.Position{X: 917, Y: 302}, ix.Color{R: 255, G: 123, B: 80}, time.Second},
	"社交-微信好友-送人气给4号": {ix.Position{X: 917, Y: 363}, ix.Color{R: 255, G: 123, B: 80}, time.Second},
	"社交-送人气":         {ix.Position{X: 379, Y: 268}, ix.Color{}, time.Second},
	"社交-送人气确定":       {ix.Position{X: 480, Y: 400}, ix.Color{}, time.Second},
	"社交-送人气不提醒":      {ix.Position{X: 370, Y: 400}, ix.Color{}, time.Second},
	"社交-送人气关闭":       {ix.Position{X: 693, Y: 110}, ix.Color{}, time.Second},

	// 自动战斗
	"自动战斗-使用": {ix.Position{X: 675, Y: 460}, ix.Color{}, time.Second},
	"自动战斗-关闭": {ix.Position{X: 738, Y: 49}, ix.Color{}, time.Second},

	// 包裹分解
	"包裹-分解":      {ix.Position{X: 855, Y: 519}, ix.ColorButtonBlue, 2 * time.Second},
	"包裹-分解装备":    {ix.Position{X: 855, Y: 519}, ix.ColorButtonOrange, 2 * time.Second},
	"包裹-分解确认-确定": {ix.Position{X: 540, Y: 488}, ix.ColorButtonOrange, 2 * time.Second},
	// 勾选"分解神器内装备"后多出的"分解注意"框, 确定按钮比常规确认框高 88px
	"包裹-分解注意-确定": {ix.Position{X: 540, Y: 400}, ix.ColorButtonOrange, 2 * time.Second},
	"包裹-分解完成-确定": {ix.Position{X: 540, Y: 488}, ix.ColorButtonOrange, 2 * time.Second},

	// 材料副本
	"材料副本-阿里安特":      {ix.Position{X: 72, Y: 195}, ix.Color{}, time.Second},
	"材料副本-卡帕莱特":      {ix.Position{X: 72, Y: 245}, ix.Color{}, time.Second},
	"材料副本-神木村":       {ix.Position{X: 72, Y: 295}, ix.Color{}, time.Second},
	"材料副本-龙之峡谷":      {ix.Position{X: 72, Y: 345}, ix.Color{}, time.Second},
	"材料副本-玩具城":       {ix.Position{X: 72, Y: 395}, ix.Color{}, time.Second},
	"材料副本-武陵桃源":      {ix.Position{X: 72, Y: 445}, ix.Color{}, time.Second},
	"材料副本-消亡旅途":      {ix.Position{X: 72, Y: 495}, ix.Color{}, time.Second},
	"材料副本-入场":        {ix.Position{X: 830, Y: 500}, ix.ColorButtonOrange, time.Second},
	"材料副本-入场-确定":     {ix.Position{X: 560, Y: 400}, ix.ColorButtonOrange, time.Second},
	"材料副本-进入副本-全部解除": {ix.Position{X: 843, Y: 426}, ix.ColorButtonWine, time.Second},
	"材料副本-进入副本-确定":   {ix.Position{X: 560, Y: 480}, ix.ColorButtonOrange, time.Second},
	"材料副本-副本结算-退出":   {ix.Position{X: 228, Y: 423}, ix.ColorButtonBlue, 5 * time.Second},

	// 精英副本
	"精英副本-普通":       {ix.Position{X: 80, Y: 90}, ix.Color{R: 188, G: 60, B: 87}, time.Second},
	"精英副本-试炼":       {ix.Position{X: 175, Y: 90}, ix.Color{}, time.Second},
	"精英副本-试炼-入场":    {ix.Position{X: 830, Y: 500}, ix.ColorButtonOrange, time.Second},
	"精英副本-试炼-结算-离开": {ix.Position{X: 259, Y: 421}, ix.ColorButtonBlue, 5 * time.Second},
	"精英副本-鬼怪蘑菇王":    {ix.Position{X: 100, Y: 130}, ix.Color{}, time.Second},
	"精英副本-古瓦洛的残痕":   {ix.Position{X: 100, Y: 200}, ix.Color{}, time.Second},
	"精英副本-法兰肯":      {ix.Position{X: 100, Y: 270}, ix.Color{}, time.Second},
	"精英副本-黑甲凶灵":     {ix.Position{X: 100, Y: 340}, ix.Color{}, time.Second},
	"精英副本-喷火龙":      {ix.Position{X: 100, Y: 410}, ix.Color{}, time.Second},
	"精英副本-战甲吹泡泡鱼王":  {ix.Position{X: 100, Y: 480}, ix.Color{}, time.Second},
	"精英副本-巨型蜈蚣":     {ix.Position{X: 100, Y: 200}, ix.Color{}, time.Second},
	"精英副本-古代黑暗石巨人":  {ix.Position{X: 100, Y: 270}, ix.Color{}, time.Second},
	"精英副本-艾菲尼娅":     {ix.Position{X: 100, Y: 340}, ix.Color{}, time.Second},
	"精英副本-驮狼雪人":     {ix.Position{X: 100, Y: 410}, ix.Color{}, time.Second},
	"精英副本-阿勒玛":      {ix.Position{X: 100, Y: 480}, ix.Color{}, time.Second},
	"精英副本-快速入场":     {ix.Position{X: 800, Y: 500}, ix.ColorButtonOrange, time.Second},
	"精英副本-入场-确定":    {ix.Position{X: 560, Y: 400}, ix.ColorButtonOrange, time.Second},
	"精英副本-副本结算-离开":  {ix.Position{X: 322, Y: 505}, ix.ColorButtonBlue, 5 * time.Second},

	// 宝石副本
	"宝石副本-模式普通": {ix.Position{X: 65, Y: 189}, ix.Color{R: 188, G: 60, B: 87}, time.Second},
	"宝石副本-模式特殊": {ix.Position{X: 86, Y: 189}, ix.Color{R: 207, G: 207, B: 207}, 2 * time.Second},
	"宝石副本-星期五":  {ix.Position{X: 855, Y: 115}, ix.Color{}, time.Second},

	"宝石副本-普通": {ix.Position{X: 100, Y: 231}, ix.Color{}, time.Second},
	"宝石副本-困难": {ix.Position{X: 100, Y: 285}, ix.Color{}, time.Second},
	"宝石副本-超难": {ix.Position{X: 100, Y: 337}, ix.Color{}, time.Second},
	"宝石副本-极难": {ix.Position{X: 100, Y: 389}, ix.Color{}, time.Second},
	"宝石副本-绝望": {ix.Position{X: 100, Y: 441}, ix.Color{}, time.Second},
	"宝石副本-噩梦": {ix.Position{X: 100, Y: 493}, ix.Color{}, time.Second},

	"宝石副本-入场":      {ix.Position{X: 820, Y: 500}, ix.ColorButtonOrange, time.Second},
	"宝石副本-入场-确定":   {ix.Position{X: 560, Y: 400}, ix.ColorButtonOrange, time.Second},
	"宝石副本-副本结算-退出": {ix.Position{X: 267, Y: 421}, ix.ColorButtonBlue, 5 * time.Second},

	// 奈特的金字塔
	"奈特的金字塔-快速组队":      {ix.Position{X: 810, Y: 500}, ix.ColorButtonOrange, time.Second},
	"奈特的金字塔-快速组队-入场确定": {ix.Position{X: 622, Y: 400}, ix.ColorButtonOrange, time.Second},
	"奈特的金字塔-混沌":        {ix.Position{X: 106, Y: 215}, ix.Color{}, time.Second},
	"奈特的金字塔-副本结算-离开":   {ix.Position{X: 250, Y: 420}, ix.ColorButtonBlue, 5 * time.Second},

	// 天空岛贸易
	"天空岛贸易-船长":      {ix.Position{X: 623, Y: 190}, ix.Color{}, time.Second},
	"天空岛贸易-前往获取战利品": {ix.Position{X: 263, Y: 490}, ix.Color{R: 84, G: 143, B: 186}, time.Second},
	"天空岛贸易-入场":      {ix.Position{X: 809, Y: 483}, ix.ColorButtonOrange, time.Second},
	"天空岛贸易-退出":      {ix.Position{X: 926, Y: 214}, ix.Color{}, time.Second},
	"天空岛贸易-退出确认":    {ix.Position{X: 590, Y: 400}, ix.Color{}, time.Second},

	// 武陵道场
	"武陵道场-入场":     {ix.Position{X: 800, Y: 500}, ix.ColorButtonOrange, time.Second},
	"武陵道场-进入":     {ix.Position{X: 400, Y: 462}, ix.ColorButtonOrange, time.Second},
	"武陵道场-挑战武陵道场": {ix.Position{X: 382, Y: 489}, ix.ColorButtonOrange, time.Second},
	"武陵道场-退出":     {ix.Position{X: 555, Y: 406}, ix.ColorButtonOrange, time.Second},
	"武陵道场-离开":     {ix.Position{X: 347, Y: 483}, ix.ColorButtonBlue, time.Second},

	// 太初森林
	"太初森林-精灵":   {ix.Position{X: 477, Y: 133}, ix.Color{R: 222, G: 156, B: 143}, time.Second},
	"太初森林-今日":   {ix.Position{X: 855, Y: 61}, ix.Color{R: 97, G: 220, B: 255}, time.Second},
	"太初森林-退出":   {ix.Position{X: 926, Y: 214}, ix.Color{}, time.Second},
	"太初森林-退出确认": {ix.Position{X: 560, Y: 400}, ix.ColorButtonOrange, 3 * time.Second},
	"太初森林-结果确认": {ix.Position{X: 450, Y: 430}, ix.ColorButtonBlue, 2 * time.Second},

	// 金钩海兵王
	"金钩海兵王-快速组队":      {ix.Position{X: 800, Y: 500}, ix.ColorButtonOrange, time.Second},
	"金钩海兵王-快速组队-入场确认": {ix.Position{X: 550, Y: 400}, ix.ColorButtonOrange, time.Second},
	"金钩海兵王-副本结算-离开":   {ix.Position{X: 250, Y: 420}, ix.ColorButtonBlue, 5 * time.Second},

	// 怪物乐园
	"怪物乐园-入场":           {ix.Position{X: 800, Y: 500}, ix.ColorButtonOrange, time.Second},
	"怪物乐园-入场-票券确认":      {ix.Position{X: 550, Y: 400}, ix.ColorButtonOrange, time.Second},
	"怪物乐园-入场-经验增益":      {ix.Position{X: 600, Y: 367}, ix.ColorButtonYellow, time.Second},
	"怪物乐园-入场-入场":        {ix.Position{X: 550, Y: 480}, ix.ColorButtonOrange, time.Second},
	"怪物乐园-副本结算-追加奖励":    {ix.Position{X: 606, Y: 388}, ix.Color{R: 232, G: 188, B: 0}, time.Second},
	"怪物乐园-副本结算-追加奖励-确定": {ix.Position{X: 550, Y: 400}, ix.ColorButtonOrange, time.Second},
	"怪物乐园-副本结算-退出":      {ix.Position{X: 250, Y: 488}, ix.ColorButtonBlue, 3 * time.Second},

	// 神秘河副本
	"神秘河副本-快速组队":      {ix.Position{X: 800, Y: 500}, ix.ColorButtonOrange, time.Second},
	"神秘河副本-快速组队-入场确认": {ix.Position{X: 550, Y: 400}, ix.ColorButtonOrange, time.Second},
	"神秘河副本-副本结算-退出":   {ix.Position{X: 250, Y: 500}, ix.ColorButtonBlue, 5 * time.Second},
	"神秘河副本-副本结算-退出2":  {ix.Position{X: 250, Y: 420}, ix.ColorButtonBlue, 5 * time.Second},
	// 神秘河副本列表 (安哈因防御战需先向右滑动才能看到)
	"神秘河副本-艾尔达光谱": {ix.Position{X: 130, Y: 120}, ix.Color{}, time.Second},
	"神秘河副本-饥饿的穆托": {ix.Position{X: 370, Y: 120}, ix.Color{}, time.Second},
	"神秘河副本-午夜追踪者": {ix.Position{X: 510, Y: 120}, ix.Color{}, time.Second},
	// "神秘河副本-灵魂拯救者":  {ix.Position{X: 850, Y: 120}, ix.Color{}, time.Second},
	// "神秘河副本-安哈因防御战": {ix.Position{X: 610, Y: 120}, ix.Color{}, time.Second},

	// 梦之操纵者
	"梦之操纵者-入场": {ix.Position{X: 830, Y: 499}, ix.ColorButtonOrange, time.Second},
	"梦之操纵者-离开": {ix.Position{X: 600, Y: 400}, ix.ColorButtonOrange, time.Second},

	// 更改角色
	"更改角色-选择角色": {ix.Position{X: 220, Y: 480}, ix.ColorButtonBlue, time.Second},
	"更改角色-上左":   {ix.Position{X: 360, Y: 180}, ix.ColorButtonYellow, time.Second},
	"更改角色-上右":   {ix.Position{X: 660, Y: 180}, ix.ColorButtonYellow, time.Second},
	"更改角色-中左":   {ix.Position{X: 360, Y: 270}, ix.ColorButtonYellow, time.Second},
	"更改角色-中右":   {ix.Position{X: 660, Y: 270}, ix.ColorButtonYellow, time.Second},
	"更改角色-下左":   {ix.Position{X: 360, Y: 360}, ix.ColorButtonYellow, time.Second},
	"更改角色-下右":   {ix.Position{X: 660, Y: 360}, ix.ColorButtonYellow, time.Second},
	"更改角色-变更":   {ix.Position{X: 650, Y: 480}, ix.ColorButtonOrange, 3 * time.Second},

	// 角色选择
	"角色选择-服务器":    {ix.Position{X: 890, Y: 125}, ix.Color{R: 229, G: 199, B: 140}, 0},
	"角色选择-游戏开始":   {ix.Position{X: 800, Y: 490}, ix.Color{}, 3 * time.Second},
	"角色选择-上一页":    {ix.Position{X: 40, Y: 270}, ix.Color{}, 2 * time.Second},
	"角色选择-下一页":    {ix.Position{X: 640, Y: 270}, ix.Color{}, 2 * time.Second},
	"角色选择-1号角色":   {ix.Position{X: 200, Y: 180}, ix.Color{}, 100 * time.Millisecond},
	"角色选择-2号角色":   {ix.Position{X: 350, Y: 180}, ix.Color{}, 100 * time.Millisecond},
	"角色选择-3号角色":   {ix.Position{X: 490, Y: 180}, ix.Color{}, 100 * time.Millisecond},
	"角色选择-4号角色":   {ix.Position{X: 130, Y: 410}, ix.Color{}, 100 * time.Millisecond},
	"角色选择-5号角色":   {ix.Position{X: 280, Y: 410}, ix.Color{}, 100 * time.Millisecond},
	"角色选择-6号角色":   {ix.Position{X: 420, Y: 410}, ix.Color{}, 100 * time.Millisecond},
	"角色选择-7号角色":   {ix.Position{X: 570, Y: 410}, ix.Color{}, 100 * time.Millisecond},
	"角色选择-选中角色页1": {ix.Position{X: 303, Y: 495}, ix.ColorRolePageSelected, time.Second},
	"角色选择-选中角色页2": {ix.Position{X: 326, Y: 495}, ix.ColorRolePageSelected, time.Second},
	"角色选择-选中角色页3": {ix.Position{X: 349, Y: 495}, ix.ColorRolePageSelected, time.Second},
	"角色选择-选中角色页4": {ix.Position{X: 372, Y: 495}, ix.ColorRolePageSelected, time.Second},
	"角色选择-选中角色页5": {ix.Position{X: 395, Y: 495}, ix.ColorRolePageSelected, time.Second},
	"角色选择-选中角色页6": {ix.Position{X: 418, Y: 495}, ix.ColorRolePageSelected, time.Second},
	// 角色训练场
	"角色训练场-补充时间":    {ix.Position{X: 819, Y: 384}, ix.ColorButtonBlue, 2 * time.Second},
	"角色训练场-补充时间-使用": {ix.Position{X: 485, Y: 240}, ix.ColorButtonYellow, time.Second},
	"角色训练场-补充时间-确定": {ix.Position{X: 431, Y: 469}, ix.ColorButtonOrange, time.Second},

	// 委托
	"委托-发布1号位": {ix.Position{X: 187, Y: 141}, ix.Color{}, time.Second},
	"委托-发布2号位": {ix.Position{X: 193, Y: 317}, ix.Color{}, time.Second},
	"委托-发布3号位": {ix.Position{X: 390, Y: 213}, ix.Color{}, time.Second},
	"委托-发布4号位": {ix.Position{X: 588, Y: 132}, ix.Color{}, time.Second},
	"委托-发布5号位": {ix.Position{X: 591, Y: 315}, ix.Color{}, time.Second},
	"委托-发布接受":  {ix.Position{X: 405, Y: 372}, ix.Color{R: 255, G: 255, B: 70}, 2 * time.Second},

	"委托-接受1号位": {ix.Position{X: 862, Y: 155}, ix.ColorMissionExist, 2 * time.Second},
	"委托-接受2号位": {ix.Position{X: 862, Y: 234}, ix.ColorMissionExist, 2 * time.Second},
	"委托-接受3号位": {ix.Position{X: 862, Y: 313}, ix.ColorMissionExist, 2 * time.Second},

	"委托-接受佣兵团": {ix.Position{X: 800, Y: 465}, ix.Color{R: 248, G: 197, B: 35}, time.Second},
	"委托-领取奖励":  {ix.Position{X: 428, Y: 482}, ix.ColorButtonOrange, 3 * time.Second},
	"委托-切换":    {ix.Position{X: 315, Y: 499}, ix.Color{R: 248, G: 197, B: 35}, 2 * time.Second},
	"委托-福利":    {ix.Position{X: 881, Y: 85}, ix.Color{R: 56, G: 220, B: 219}, 2 * time.Second},
	"委托-福利-购买": {ix.Position{X: 536, Y: 424}, ix.ColorButtonOrange, 2 * time.Second},
	// 服务器活动期间: 接受佣兵团后弹出的"立即完成委托"确认框
	"委托-立即完成-确定": {ix.Position{X: 646, Y: 402}, ix.ColorButtonOrange, time.Second},
	// 商店
	"商店-收藏-1号商品":   {ix.Position{X: 155, Y: 250}, ix.ColorButtonYellow, 2 * time.Second},
	"商店-收藏-2号商品":   {ix.Position{X: 288, Y: 250}, ix.ColorButtonYellow, 2 * time.Second},
	"商店-商品详情-收藏图标": {ix.Position{X: 509, Y: 486}, ix.ColorFavorite, 2 * time.Second},
	"商店-商品详情-购买":   {ix.Position{X: 815, Y: 500}, ix.ColorButtonOrange, 2 * time.Second},
	"商店-商品详情-关闭":   {ix.Position{X: 918, Y: 34}, ix.ColorWhite, 2 * time.Second},
	"商店-购买道具-购买":   {ix.Position{X: 540, Y: 400}, ix.ColorButtonOrange, 2 * time.Second},

	// 每日领主
	"每日领主-教程":          {ix.Position{X: 694, Y: 97}, ix.ColorFavorite, time.Second},
	"每日领主-入场":          {ix.Position{X: 818, Y: 488}, ix.ColorButtonOrange, time.Second},
	"每日领主-副本-退出":       {ix.Position{X: 243, Y: 389}, ix.ColorButtonBlue, 5 * time.Second},
	"每日领主-副本-返回菜单":     {ix.Position{X: 413, Y: 389}, ix.ColorButtonBlue, 5 * time.Second},
	"每日领主-批量快速通关":      {ix.Position{X: 136, Y: 511}, ix.ColorButtonWine, time.Second},
	"每日领主-批量快速通关-快速通关": {ix.Position{X: 531, Y: 486}, ix.ColorButtonOrange, time.Second},
	"每日领主-扎昆":          {ix.Position{X: 82, Y: 138}, ix.Color{}, time.Second},
	"每日领主-暗黑龙王":        {ix.Position{X: 82, Y: 203}, ix.Color{}, time.Second},
	"每日领主-品克缤":         {ix.Position{X: 82, Y: 268}, ix.Color{}, time.Second},
	"每日领主-希纳斯":         {ix.Position{X: 82, Y: 333}, ix.Color{}, time.Second},
	"每日领主-蝙蝠怪":         {ix.Position{X: 82, Y: 397}, ix.Color{}, time.Second},
	"每日领主-班雷昂":         {ix.Position{X: 82, Y: 461}, ix.Color{}, time.Second},
	"每日领主-跳过确定":        {ix.Position{X: 405, Y: 129}, ix.ColorTitleGray, time.Second},
	"每日领主-跳过确定-确定":     {ix.Position{X: 535, Y: 400}, ix.ColorButtonOrange, time.Second},
}

func LabelCheck(ctx context.Context, names ...string) bool {
	// log.Printf("LabelCheck - label(%s)\n", strings.Join(names, ", "))
	for _, name := range names {
		lbl, ok := labels[name]
		if !ok {
			log.Error(ctx, "标签检查", "label", name, "err", "missing")
			return false
		}
		if !ix.GetPixel(lbl.Position).Equals(lbl.Color) {
			return false
		}
	}
	return true
}

func LabelWait(ctx context.Context, name string, timeout time.Duration) {
	log.Info(ctx, "标签等待", "label", name, "timeout", timeout)
	lbl, ok := labels[name]
	if !ok {
		log.Error(ctx, "标签等待", "label", name, "err", "missing")
		return
	}
	st := time.Now()
	ddl := st.Add(timeout)
	// 卡死判定: 超时后统一再等 60s (所有等待一律 timeout + 60s)
	recoverAt := ddl.Add(recoverGraceMin)
	for {
		select {
		case <-ctx.Done():
			log.Debug(ctx, "标签等待中止(停止)", "label", name)
			return
		default:
		}
		cur := ix.GetPixel(lbl.Position)
		if cur.Equals(lbl.Color) {
			log.Debug(ctx, "标签等待完成", "label", name, "timeout", timeout, "cost", time.Since(st))
			return
		}
		if time.Now().After(ddl) {
			log.Info(ctx, "标签等待", "label", name, "timeout", timeout, "position", lbl.Position, "color", cur, "target", lbl.Color)
			ix.Beep()
		}
		if time.Now().After(recoverAt) {
			log.Warn(ctx, "标签等待卡死", "label", name, "waited", time.Since(st))
			panic(name)
		}
		if ix.WaitOrPass(ctx, time.Second) {
			log.Debug(ctx, "标签等待中止", "label", name, "timeout", timeout, "cost", time.Since(st))
			return
		}
	}
}

func LabelClick(ctx context.Context, name string) {
	// 已停止则不再执行点击, 否则停止后仍会继续操作游戏
	if ctx.Err() != nil {
		log.Debug(ctx, "标签点击中止(停止)", "label", name)
		return
	}
	log.Debug(ctx, "标签点击", "label", name)
	lbl, ok := labels[name]
	if !ok {
		log.Error(ctx, "标签点击", "label", name, "err", "missing")
		return
	}
	ix.Tap(lbl.Position)
	if lbl.ClickDelay > 0 {
		SleepCtx(ctx, lbl.ClickDelay)
	}
}

func LabelWaitClick(ctx context.Context, name string, timeout time.Duration) {
	LabelWait(ctx, name, timeout)
	LabelClick(ctx, name)
}

func LabelColor(ctx context.Context, name string) ix.Color {
	lbl, ok := labels[name]
	if !ok {
		log.Error(ctx, "标签颜色", "label", name, "err", "missing")
		return ix.Color{}
	}
	return ix.GetPixel(lbl.Position)
}
