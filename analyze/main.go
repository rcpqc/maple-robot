package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"maple-robot/config"
)

type Interval struct {
	StartTime time.Time
	EndTime   time.Time
}

func (o Interval) Seconds() int {
	if o.EndTime.IsZero() {
		return 0
	}
	return int(o.EndTime.Sub(o.StartTime).Seconds())
}

type Task struct {
	Name     string
	Interval Interval
}

type Role struct {
	Id        string
	Class     string
	Intervals []Interval
	Tasks     map[string]*Task
	// attrs
	Exp      string
	StartExp string
	Bpu      string
}

func main() {
	today := time.Now().Format(time.DateOnly)
	logFile := flag.String("logfile", fmt.Sprintf("logs/%s.log", today), "日志文件")
	outFile := flag.String("outfile", fmt.Sprintf("logs/%s.csv", today), "输出文件")
	flag.Parse()
	log.Printf("analyze %s => %s", *logFile, *outFile)

	records, err := config.LoadRecords(*logFile)
	if err != nil {
		log.Fatal(err)
	}

	// 按日志时间顺序，统计角色各任务阶段耗时
	mroles := map[string]*Role{}
	for _, r := range records {
		id := config.GetRecordAttr(r, "role")
		switch r.Message {
		case "角色日常开始":
			// 已经存在，说明该角色是中断后继续，直接增加时间间隔
			if role, ok := mroles[id]; ok {
				role.Intervals = append(role.Intervals, Interval{StartTime: r.Time})
			} else {
				class := config.GetRecordAttr(r, "class")
				mroles[id] = &Role{
					Id:        id,
					Class:     class,
					Intervals: []Interval{{StartTime: r.Time}},
					Tasks:     map[string]*Task{},
				}
			}
		case "任务开始":
			task := config.GetRecordAttr(r, "task")
			role := mroles[id]
			role.Tasks[task] = &Task{Name: task, Interval: Interval{StartTime: r.Time}}
		case "任务完成", "任务放弃", "任务缺失":
			// "任务缺失" 是旧文案, 保留兼容历史日志。
			// 任务被放弃时可能没有对应的"任务开始", 因此不能假设条目一定存在。
			task := config.GetRecordAttr(r, "task")
			role := mroles[id]
			if t, ok := role.Tasks[task]; ok {
				t.Interval.EndTime = r.Time
			}
			role.Intervals[len(role.Intervals)-1].EndTime = r.Time
		case "角色日常结束", "角色日常放弃":
			role := mroles[id]
			role.Intervals[len(role.Intervals)-1].EndTime = r.Time
		case "角色属性":
			exp := config.GetRecordAttr(r, "exp")
			bpu := config.GetRecordAttr(r, "bpu")
			role := mroles[id]
			if role.StartExp == "" {
				role.StartExp = exp
			}
			role.Exp = exp
			role.Bpu = bpu
		}
	}

	roles := slices.Collect(maps.Values(mroles))
	slices.SortFunc(roles, func(a, b *Role) int { return strings.Compare(a.Id, b.Id) })

	mnames := map[string]struct{}{}
	for _, role := range roles {
		for _, task := range role.Tasks {
			mnames[task.Name] = struct{}{}
		}
	}
	names := slices.Collect(maps.Keys(mnames))
	slices.Sort(names)

	// 输出
	fOut, _ := os.Create(*outFile)
	headers := []string{"id", "角色", "角色耗时(s)", "任务耗时(s)", "角色切换", "经验值", "经验值增量", "背包利用率"}
	headers = append(headers, names...)
	fOut.WriteString(strings.Join(headers, ",") + "\n")
	for _, role := range roles {
		// 计算角色总耗时
		roleCost := 0
		for _, interval := range role.Intervals {
			roleCost += interval.Seconds()
		}
		// 计算各个任务耗时
		taskCost := 0
		// id, class, role_cost, task_cost, _cost, exp, delta_exp, bpu
		columns := []string{role.Id, role.Class, "", "", "", "", "", ""}
		for _, name := range names {
			if task, ok := role.Tasks[name]; ok {
				cost := task.Interval.Seconds()
				taskCost += cost
				columns = append(columns, strconv.Itoa(int(cost)))
			} else {
				columns = append(columns, "0")
			}
		}
		var sexp, exp float64
		fmt.Sscanf(role.StartExp, "%f%%", &sexp)
		fmt.Sscanf(role.Exp, "%f%%", &exp)
		dexp := exp - sexp
		if dexp < 0 {
			dexp += 100
		}
		columns[2] = strconv.Itoa(roleCost)
		columns[3] = strconv.Itoa(taskCost)
		columns[4] = strconv.Itoa(roleCost - taskCost)

		columns[5] = role.Exp
		columns[6] = fmt.Sprintf("%.2f%%", dexp)
		columns[7] = role.Bpu

		fOut.WriteString(strings.Join(columns, ",") + "\n")
	}
	fOut.Close()
}
