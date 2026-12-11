package web

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"maple-robot/config"
	"maple-robot/ix"
	"maple-robot/log"
	"maple-robot/scripts"

	"github.com/rcpqc/expr"
)

// Runner controls the robot execution loop.
type Runner struct {
	mu     sync.Mutex
	cancel context.CancelFunc // 停止整个挂机 (Web「停止」)

	currentRole string
	currentTask string
	roleIdx     int
	totalRoles  int
	running     bool
	startTime   time.Time

	logHub *LogHub
}

// NewRunner creates a Runner. Roles, log file and records are loaded on each
// Start() so that cross-day launches pick up the current day's log file and
// the latest scripts.yaml.
func NewRunner(logHub *LogHub) *Runner {
	return &Runner{
		logHub: logHub,
	}
}

// StatusResp is returned by the status API.
type StatusResp struct {
	Running     bool   `json:"running"`
	CurrentRole string `json:"current_role"`
	CurrentTask string `json:"current_task"`
	RoleIdx     int    `json:"role_idx"`
	TotalRoles  int    `json:"total_roles"`
	StartTime   string `json:"start_time"`
}

// Status returns the current runner state.
func (r *Runner) Status() StatusResp {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := ""
	if !r.startTime.IsZero() {
		st = r.startTime.Format(time.DateTime)
	}
	return StatusResp{
		Running:     r.running,
		CurrentRole: r.currentRole,
		CurrentTask: r.currentTask,
		RoleIdx:     r.roleIdx,
		TotalRoles:  r.totalRoles,
		StartTime:   st,
	}
}

// Start begins executing roles in a background goroutine.
// Returns an error if already running.
func (r *Runner) Start() error {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return fmt.Errorf("already running")
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.running = true
	r.startTime = time.Now()
	r.currentRole = ""
	r.currentTask = ""
	r.roleIdx = 0
	r.totalRoles = 0
	r.mu.Unlock()

	go r.run(ctx)
	return nil
}

// Stop cancels the current execution.
func (r *Runner) Stop() {
	r.mu.Lock()
	cancel := r.cancel
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

const stopTimeout = 30 * time.Second

// StopWait cancels and waits for execution to finish within the default timeout.
// Returns an error if the runner does not stop within the timeout.
func (r *Runner) StopWait() error {
	return r.StopWaitTimeout(stopTimeout)
}

// StopWaitTimeout cancels execution and waits up to timeout for it to finish.
func (r *Runner) StopWaitTimeout(timeout time.Duration) error {
	r.Stop()
	ddl := time.Now().Add(timeout)
	for {
		r.mu.Lock()
		run := r.running
		r.mu.Unlock()
		if !run {
			return nil
		}
		if time.Now().After(ddl) {
			return fmt.Errorf("stop timeout after %v", timeout)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (r *Runner) run(ctx context.Context) {
	// 兜底: 后台 goroutine 的未捕获 panic 会终止整个进程(Web 面板一起挂)。
	// 字符串 panic 是标签等待卡死, 这里再兜一次设备恢复并优雅收尾。
	defer func() {
		if v := recover(); v != nil {
			label, ok := v.(string)
			if !ok {
				panic(v) // 真正的 bug, 保留原始 panic
			}
			log.Warn(ctx, "运行流程卡死, 执行恢复", "label", label)
			ix.Recover(ctx)
			r.finish()
		}
	}()

	// 按点击当天生成日志文件 (支持跨天启动)
	logFile := "logs/" + time.Now().Format(time.DateOnly) + ".log"
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_RDWR, os.ModePerm)
	if err != nil {
		fmt.Printf("[runner] 打开日志文件失败: %v\n", err)
		r.finish()
		return
	}
	defer f.Close()

	baseLogger := log.New(io.MultiWriter(os.Stdout, f, r.logHub))

	// 无论正常跑完、中途停止还是恢复失败, 都在本轮结束时生成日报。
	// 显式传日期: 跨天挂机时 analyze 默认按当前日期会找错文件。
	// 失败必须记日志, 之前 .Run() 静默忽略错误导致 csv 长期缺失无人发现。
	defer func() {
		outFile := strings.TrimSuffix(logFile, ".log") + ".csv"
		out, err := exec.Command("./bin/analyze", "-logfile", logFile, "-outfile", outFile).CombinedOutput()
		if err != nil {
			baseLogger.Warn("生成日报失败", "err", err, "output", string(out))
		}
	}()

	// 每次启动重新加载角色 (支持跨天/热更新 scripts.yaml)
	roles, err := config.LoadRoles()
	if err != nil {
		baseLogger.Error("加载角色失败", "err", err)
		r.finish()
		return
	}

	r.mu.Lock()
	r.totalRoles = len(roles)
	r.mu.Unlock()

	// 加载当日任务记录 (按当天日志文件)
	records, _ := config.LoadTaskRecords(logFile)
	ctx = config.WithRecords(ctx, records)

	// 启动时假设游戏已停留在某个已登录角色的世界界面:
	// 第一个需要执行的角色直接使用当前登录角色, 后续角色通过"导航→更改角色"切换。
	first := true

	for i, role := range roles {
		// 每个角色最多允许两次卡死恢复, 第二次恢复后结束挂机(不再切换角色)
		recoverCount := 0
		stopRun := false
		select {
		case <-ctx.Done():
			r.finish()
			return
		default:
		}

		index := (i/7+1)*100 + (i%7 + 1)
		roleid := strconv.FormatInt(int64(index), 10)

		r.mu.Lock()
		r.roleIdx = i + 1
		r.currentRole = role.Class
		r.currentTask = ""
		r.mu.Unlock()

		ctx = scripts.WithRole(ctx, index, role.Class)
		ctx = log.WithLogger(ctx, baseLogger.With("role", index, "class", role.Class))

		// skip if already done today
		if _, ok := config.GetRecord(ctx, roleid, "", "角色日常结束"); ok {
			log.Info(ctx, "角色日常跳过")
			continue
		}

		// load script
		if role.Script == "" {
			role.Script = "205"
		}
		if role.Script == "skip" {
			log.Info(ctx, "角色跳过", "script", "skip")
			continue
		}
		script, err := config.LoadScript(role.Script)
		if err != nil {
			log.Error(ctx, "脚本加载", "script", role.Script, "err", err)
			continue
		}

		// login / switch role
		log.Info(ctx, "角色日常开始")
		// 入场/切角色阶段同样调用 LabelWait(WaitEnter/NextRole), 卡死 panic 必须
		// 在角色循环内接住, 否则会冒泡到 goroutine 顶层把整个进程带崩。
		// 恢复后 BootToWorld 已回到世界界面, 继续执行当前角色的任务。
		func() {
			defer func() {
				if v := recover(); v != nil {
					label, ok := v.(string)
					if !ok {
						panic(v)
					}
					log.Warn(ctx, "入场卡死, 执行恢复", "label", label)
					recoverCount++
					recovered := ix.Recover(ctx)
					if recoverCount >= 2 {
						log.Info(ctx, "恢复次数超限, 结束挂机", "recover", recoverCount, "recovered", recovered)
						stopRun = true
					}
				}
			}()
			if first {
				// 先置位再等入场, 避免入场失败后下一个角色跳过切角色导致串号
				first = false
				scripts.WaitEnter(ctx)
			} else {
				scripts.NextRole(ctx)
				scripts.WaitEnter(ctx)
			}
		}()
		if stopRun {
			r.finish()
			return
		}

		// collect stats
		log.Info(ctx, "角色属性",
			"bpu", fmt.Sprintf("%.0f%%", scripts.BackpackUtilizationRatio()*100),
			"exp", fmt.Sprintf("%.2f%%", scripts.ExpRatio()*100),
		)

		// execute tasks
		for _, task := range script.Tasks {
			select {
			case <-ctx.Done():
				r.finish()
				return
			default:
			}

			r.mu.Lock()
			r.currentTask = task.Key()
			r.mu.Unlock()

			vars := expr.Vars{"index": index, "weekday": int64(time.Now().Weekday())}
			if !task.Condition.Match(vars) {
				continue
			}
			if _, ok := config.GetRecord(ctx, roleid, task.Key(), "任务完成"); ok {
				continue
			}
			if _, ok := config.GetRecord(ctx, roleid, task.Key(), "任务入场"); ok {
				continue
			}
			if config.IsTaskDisabled(role.Script, task.Key()) {
				continue
			}
			// 每个任务包一层: 标签等待卡死会 panic(标签名字符串),
			// 在这里统一恢复设备并结束当前任务, runner 继续下一个任务。
			func() {
				defer func() {
					if v := recover(); v != nil {
						label, ok := v.(string)
						if !ok {
							panic(v) // 真正的 bug, 保留原始 panic
						}
						log.Warn(ctx, "任务卡死, 执行恢复", "task", task.Key(), "label", label)
						log.Info(ctx, "任务放弃", "task", task.Key(), "reason", "卡死恢复")
						recoverCount++
						recovered := ix.Recover(ctx)
						if recoverCount >= 2 {
							log.Info(ctx, "恢复次数超限, 结束挂机", "recover", recoverCount, "recovered", recovered)
							stopRun = true
						}
					}
				}()
				task.Execute(ctx)
			}()
			if stopRun {
				break
			}
		}

		if stopRun {
			r.mu.Lock()
			r.currentTask = ""
			r.mu.Unlock()
			r.finish()
			return
		}

		r.mu.Lock()
		r.currentTask = ""
		r.mu.Unlock()

		// collect stats after
		log.Info(ctx, "角色属性",
			"bpu", fmt.Sprintf("%.0f%%", scripts.BackpackUtilizationRatio()*100),
			"exp", fmt.Sprintf("%.2f%%", scripts.ExpRatio()*100),
		)
		log.Info(ctx, "角色日常结束")
	}

	// all done
	scripts.Exit(ctx)
	r.finish()
}

func (r *Runner) finish() {
	r.mu.Lock()
	r.running = false
	r.cancel = nil
	r.mu.Unlock()
}
