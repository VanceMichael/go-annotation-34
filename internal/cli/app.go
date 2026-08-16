// Package cli 实现 arenactl 命令行。
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"roboarena/internal/gateway"
	"roboarena/internal/httpapi"
	"roboarena/internal/judge"
	"roboarena/internal/model"
	"roboarena/internal/report"
	"roboarena/internal/roster"
	"roboarena/internal/scene"
	"roboarena/internal/score"
	"roboarena/internal/seed"
)

// 退出码约定，与 README 保持一致。
const (
	// ExitOK 成功。
	ExitOK = 0
	// ExitUsage 用法错误或未归类的内部错误。
	ExitUsage = 1
	// ExitInvalidArg 参数非法。
	ExitInvalidArg = 2
	// ExitConflict 业务冲突。
	ExitConflict = 3
	// ExitChannel 裁判通道被取消或超时。
	ExitChannel = 4
	// ExitNotFound 资源不存在。
	ExitNotFound = 5
	// ExitDataIssue 数据不足或一致性问题。
	ExitDataIssue = 6
)

// classify 把错误映射为退出码。
func classify(err error) int {
	switch {
	case err == nil:
		return ExitOK
	case errors.Is(err, model.ErrTeamNotFound),
		errors.Is(err, model.ErrRobotNotFound),
		errors.Is(err, model.ErrEventNotFound):
		return ExitNotFound
	case errors.Is(err, model.ErrClassMismatch),
		errors.Is(err, model.ErrRunRejected):
		return ExitConflict
	case errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, context.Canceled),
		errors.Is(err, model.ErrJudgeChannelThrottled),
		errors.Is(err, model.ErrJudgeChannelUnavailable):
		return ExitChannel
	case errors.Is(err, model.ErrRubricMissing),
		errors.Is(err, model.ErrRubricInvalid),
		errors.Is(err, model.ErrScoreMismatch),
		errors.Is(err, model.ErrRankUnstable):
		return ExitDataIssue
	case errors.Is(err, model.ErrUnknownDiscipline),
		errors.Is(err, model.ErrUnknownRobotClass),
		errors.Is(err, model.ErrUnknownCriterion),
		errors.Is(err, model.ErrInvalidTeam),
		errors.Is(err, model.ErrInvalidRobot),
		errors.Is(err, model.ErrInvalidEvent),
		errors.Is(err, model.ErrInvalidRun):
		return ExitInvalidArg
	default:
		return ExitUsage
	}
}

type app struct {
	out io.Writer
	err io.Writer
}

// Run 执行一次命令行调用并返回退出码。
func Run(args []string, out, errOut io.Writer) int {
	a := &app{out: out, err: errOut}
	if len(args) < 2 {
		a.usage()
		return ExitUsage
	}
	code, err := a.route(args[1:])
	if err != nil {
		fmt.Fprintf(a.err, "错误: %v\n", err)
	}
	return code
}

func (a *app) usage() {
	fmt.Fprint(a.err, `arenactl —— 世界人形机器人运动会赛程编排与场景赛计分

用法:
  arenactl team list
  arenactl robot list
  arenactl event list
  arenactl event show --event E-SCENE-A
  arenactl score compute [--event E-SCENE-A]
  arenactl score rank --event E-SCENE-A
  arenactl judge batch --runs 4 --first-timeout 50ms --rest-timeout 5s \
                       --first-latency 5s --rest-latency 10ms
  arenactl report schedule
  arenactl report medals
  arenactl report scale
  arenactl serve --addr 127.0.0.1:8080
  arenactl selfcheck

退出码: 0 成功 / 1 用法或未归类 / 2 参数非法 / 3 业务冲突 /
        4 裁判通道取消或超时 / 5 资源不存在 / 6 数据不足或一致性问题
`)
}

func (a *app) route(args []string) (int, error) {
	switch args[0] {
	case "team":
		return a.runTeam(args[1:])
	case "robot":
		return a.runRobot(args[1:])
	case "event":
		return a.runEvent(args[1:])
	case "score":
		return a.runScore(args[1:])
	case "judge":
		return a.runJudge(args[1:])
	case "report":
		return a.runReport(args[1:])
	case "serve":
		return a.runServe(args[1:])
	case "selfcheck":
		return a.runSelfcheck()
	case "help", "-h", "--help":
		a.usage()
		return ExitOK, nil
	default:
		a.usage()
		return ExitUsage, fmt.Errorf("未知子命令 %q", args[0])
	}
}

func (a *app) emit(v any) error {
	enc := json.NewEncoder(a.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// buildRoster 构造参赛队与机器人台账。
func buildRoster() (*roster.Registry, error) {
	r := roster.NewRegistry()
	if err := r.AddTeams(seed.Teams()); err != nil {
		return nil, err
	}
	if err := r.AddRobots(seed.Robots()); err != nil {
		return nil, err
	}
	return r, nil
}

// buildEvents 构造赛项台账。
func buildEvents() (*scene.Registry, error) {
	reg := scene.NewRegistry()
	if err := reg.AddAll(seed.Events()); err != nil {
		return nil, err
	}
	return reg, nil
}

func (a *app) runTeam(args []string) (int, error) {
	if len(args) == 0 || args[0] != "list" {
		return ExitUsage, fmt.Errorf("team 需要子命令 list")
	}
	r, err := buildRoster()
	if err != nil {
		return classify(err), err
	}
	teams := r.Teams()
	lines := make([]string, 0, len(teams))
	for _, t := range teams {
		lines = append(lines, roster.DescribeTeam(t))
	}
	if eerr := a.emit(map[string]any{
		"teams": teams, "describe": lines, "count": len(teams),
	}); eerr != nil {
		return ExitUsage, eerr
	}
	return ExitOK, nil
}

func (a *app) runRobot(args []string) (int, error) {
	if len(args) == 0 || args[0] != "list" {
		return ExitUsage, fmt.Errorf("robot 需要子命令 list")
	}
	r, err := buildRoster()
	if err != nil {
		return classify(err), err
	}
	robots := r.Robots()
	lines := make([]string, 0, len(robots))
	for _, b := range robots {
		lines = append(lines, roster.Describe(b))
	}
	counts := r.CountByClass()
	byClass := make(map[string]int, len(counts))
	for k, v := range counts {
		byClass[string(k)] = v
	}
	if eerr := a.emit(map[string]any{
		"robots": robots, "describe": lines, "count": len(robots), "by_class": byClass,
	}); eerr != nil {
		return ExitUsage, eerr
	}
	return ExitOK, nil
}

func (a *app) runEvent(args []string) (int, error) {
	if len(args) == 0 {
		return ExitUsage, fmt.Errorf("event 需要子命令 list 或 show")
	}
	reg, err := buildEvents()
	if err != nil {
		return classify(err), err
	}
	switch args[0] {
	case "list":
		events := reg.List()
		lines := make([]string, 0, len(events))
		for _, e := range events {
			lines = append(lines, scene.Describe(e))
		}
		if eerr := a.emit(map[string]any{
			"events":        events,
			"describe":      lines,
			"count":         len(events),
			"scored_events": reg.ScoredEvents(),
		}); eerr != nil {
			return ExitUsage, eerr
		}
		return ExitOK, nil
	case "show":
		fs := flag.NewFlagSet("event show", flag.ContinueOnError)
		fs.SetOutput(a.err)
		id := fs.String("event", "E-SCENE-A", "赛项编号")
		if perr := fs.Parse(args[1:]); perr != nil {
			return ExitInvalidArg, perr
		}
		e, gerr := reg.Get(*id)
		if gerr != nil {
			return classify(gerr), gerr
		}
		criteria := []string{}
		if e.Rubric != nil {
			for _, c := range e.Rubric.Criteria() {
				criteria = append(criteria, string(c))
			}
		}
		if eerr := a.emit(map[string]any{
			"event":    e,
			"describe": scene.Describe(e),
			"scored":   e.Scored(),
			"criteria": criteria,
		}); eerr != nil {
			return ExitUsage, eerr
		}
		return ExitOK, nil
	default:
		return ExitUsage, fmt.Errorf("未知 event 子命令 %q", args[0])
	}
}

func (a *app) runScore(args []string) (int, error) {
	if len(args) == 0 {
		return ExitUsage, fmt.Errorf("score 需要子命令 compute 或 rank")
	}
	reg, err := buildEvents()
	if err != nil {
		return classify(err), err
	}
	switch args[0] {
	case "compute":
		return a.runScoreCompute(reg, args[1:])
	case "rank":
		return a.runScoreRank(reg, args[1:])
	default:
		return ExitUsage, fmt.Errorf("未知 score 子命令 %q", args[0])
	}
}

func (a *app) runScoreCompute(reg *scene.Registry, args []string) (int, error) {
	fs := flag.NewFlagSet("score compute", flag.ContinueOnError)
	fs.SetOutput(a.err)
	eventID := fs.String("event", "", "只计算指定赛项")
	if perr := fs.Parse(args); perr != nil {
		return ExitInvalidArg, perr
	}

	runs := seed.Runs()

	if *eventID != "" {
		ev, gerr := reg.Get(*eventID)
		if gerr != nil {
			return classify(gerr), gerr
		}
		t, cerr := score.Compute(ev, runs)
		if cerr != nil {
			return classify(cerr), cerr
		}
		if len(t.Skipped) > 0 {
			payload := map[string]any{
				"event_id":  ev.ID,
				"scored":    false,
				"skipped":   t.Skipped,
				"results":   0,
				"ok":        false,
				"exit_code": ExitDataIssue,
				"message":   t.Skipped[0].Reason,
			}
			if eerr := a.emit(payload); eerr != nil {
				return ExitUsage, eerr
			}
			err := fmt.Errorf("%w: 赛项 %s 无法按维度计分", model.ErrRubricMissing, ev.ID)
			return classify(err), err
		}
		if eerr := a.emit(map[string]any{
			"event_id": ev.ID,
			"scored":   true,
			"results":  t.Results,
			"best":     t.Best,
			"ok":       true,
		}); eerr != nil {
			return ExitUsage, eerr
		}
		return ExitOK, nil
	}

	tallies, skipped, cerr := score.ComputeAll(reg.List(), runs)
	if cerr != nil {
		return classify(cerr), cerr
	}
	scored := 0
	results := 0
	for _, t := range tallies {
		scored++
		results += len(t.Results)
	}
	skippedIDs := make([]string, 0, len(skipped))
	for _, s := range skipped {
		skippedIDs = append(skippedIDs, s.EventID)
	}
	sort.Strings(skippedIDs)

	if eerr := a.emit(map[string]any{
		"events":        len(reg.List()),
		"events_scored": scored,
		"skipped":       len(skipped),
		"skipped_ids":   skippedIDs,
		"results":       results,
		"tallies":       tallies,
		"ok":            true,
	}); eerr != nil {
		return ExitUsage, eerr
	}
	return ExitOK, nil
}

func (a *app) runScoreRank(reg *scene.Registry, args []string) (int, error) {
	fs := flag.NewFlagSet("score rank", flag.ContinueOnError)
	fs.SetOutput(a.err)
	eventID := fs.String("event", "E-SCENE-A", "赛项编号")
	if perr := fs.Parse(args); perr != nil {
		return ExitInvalidArg, perr
	}
	ev, gerr := reg.Get(*eventID)
	if gerr != nil {
		return classify(gerr), gerr
	}
	t, cerr := score.Compute(ev, seed.Runs())
	if cerr != nil {
		return classify(cerr), cerr
	}
	if len(t.Skipped) > 0 {
		err := fmt.Errorf("%w: 赛项 %s 无法按维度计分", model.ErrRubricMissing, ev.ID)
		return classify(err), err
	}
	standings := score.Rank(t, seed.RobotTeam())
	if verr := score.Verify(t, standings); verr != nil {
		return classify(verr), verr
	}
	lines := make([]string, 0, len(standings))
	for _, s := range standings {
		lines = append(lines, score.Describe(s))
	}
	if eerr := a.emit(map[string]any{
		"event_id":  ev.ID,
		"standings": standings,
		"describe":  lines,
		"ok":        true,
	}); eerr != nil {
		return ExitUsage, eerr
	}
	return ExitOK, nil
}

func (a *app) runJudge(args []string) (int, error) {
	if len(args) == 0 || args[0] != "batch" {
		return ExitUsage, fmt.Errorf("judge 需要子命令 batch")
	}
	fs := flag.NewFlagSet("judge batch", flag.ContinueOnError)
	fs.SetOutput(a.err)
	runs := fs.Int("runs", 4, "批量判分的调用次数")
	firstTimeout := fs.Duration("first-timeout", 50*time.Millisecond, "首次调用的超时")
	restTimeout := fs.Duration("rest-timeout", 5*time.Second, "后续调用的超时")
	firstLatency := fs.Duration("first-latency", 5*time.Second, "首次调用的通道耗时")
	restLatency := fs.Duration("rest-latency", 10*time.Millisecond, "后续调用的通道耗时")
	if perr := fs.Parse(args[1:]); perr != nil {
		return ExitInvalidArg, perr
	}
	if *runs <= 0 {
		err := fmt.Errorf("%w: runs 必须为正", model.ErrInvalidRun)
		return classify(err), err
	}

	client := gateway.NewClient(seed.JudgeChannel())
	defer client.Close()
	orc := judge.NewOrchestrator(client)

	attempts := judge.BuildAttempts(seed.JudgeRunIDs(*runs),
		*firstTimeout, *restTimeout, *firstLatency, *restLatency)
	wantFailures := judge.ExpectedFailures(attempts)

	outcomes, berr := orc.RunBatch(context.Background(), attempts)
	if berr != nil {
		return classify(berr), berr
	}
	sum := orc.Summarise(outcomes)
	ok := sum.Failures == wantFailures

	payload := map[string]any{
		"channel":           client.Channel(),
		"runs":              *runs,
		"first_timeout_ms":  firstTimeout.Milliseconds(),
		"rest_timeout_ms":   restTimeout.Milliseconds(),
		"first_latency_ms":  firstLatency.Milliseconds(),
		"rest_latency_ms":   restLatency.Milliseconds(),
		"expected_failures": wantFailures,
		"outcomes":          outcomes,
		"summary":           sum,
		"first_failure":     judge.FirstFailure(outcomes),
		"ok":                ok,
	}
	if eerr := a.emit(payload); eerr != nil {
		return ExitUsage, eerr
	}
	if !ok {
		err := fmt.Errorf("%w: 预期 %d 次调用失败, 实际 %d 次（超时中止 %d 次）",
			model.ErrJudgeChannelThrottled, wantFailures, sum.Failures, sum.TimedOut)
		return classify(err), err
	}
	return ExitOK, nil
}

func (a *app) runReport(args []string) (int, error) {
	if len(args) == 0 {
		return ExitUsage, fmt.Errorf("report 需要子命令 schedule、medals 或 scale")
	}
	r, err := buildRoster()
	if err != nil {
		return classify(err), err
	}
	reg, rerr := buildEvents()
	if rerr != nil {
		return classify(rerr), rerr
	}
	switch args[0] {
	case "schedule":
		rows := report.Schedule(reg)
		if eerr := a.emit(map[string]any{"rows": rows, "count": len(rows)}); eerr != nil {
			return ExitUsage, eerr
		}
		return ExitOK, nil
	case "medals":
		tallies, _, cerr := score.ComputeAll(reg.List(), seed.Runs())
		if cerr != nil {
			return classify(cerr), cerr
		}
		all := make([]score.Standing, 0, 16)
		for _, t := range tallies {
			all = append(all, score.Rank(t, seed.RobotTeam())...)
		}
		rows := report.Medals(r, all)
		if eerr := a.emit(map[string]any{
			"rows": rows, "standings": len(all), "ok": true,
		}); eerr != nil {
			return ExitUsage, eerr
		}
		return ExitOK, nil
	case "scale":
		sum := report.Scale(r, reg)
		if eerr := a.emit(map[string]any{
			"summary": sum, "describe": report.Describe(sum),
		}); eerr != nil {
			return ExitUsage, eerr
		}
		return ExitOK, nil
	default:
		return ExitUsage, fmt.Errorf("未知 report 子命令 %q", args[0])
	}
}

func (a *app) runServe(args []string) (int, error) {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(a.err)
	addr := fs.String("addr", "127.0.0.1:8080", "监听地址")
	if perr := fs.Parse(args); perr != nil {
		return ExitInvalidArg, perr
	}
	srv, err := httpapi.New()
	if err != nil {
		return classify(err), err
	}
	fmt.Fprintf(a.err, "arenactl 正在监听 %s（接口无鉴权，仅供内网或本地演练）\n", *addr)
	if lerr := http.ListenAndServe(*addr, srv.Handler()); lerr != nil {
		return ExitUsage, lerr
	}
	return ExitOK, nil
}

func (a *app) runSelfcheck() (int, error) {
	type item struct {
		Name string `json:"name"`
		OK   bool   `json:"ok"`
		Note string `json:"note,omitempty"`
	}
	checks := make([]item, 0, 8)
	add := func(name string, ok bool, note string) {
		checks = append(checks, item{Name: name, OK: ok, Note: note})
	}
	note := func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}

	r, err := buildRoster()
	add("参赛台账装载", err == nil, note(err))
	reg, rerr := buildEvents()
	add("赛项台账装载", rerr == nil, note(rerr))

	if err == nil && rerr == nil {
		// 未配置评分细则的赛项必须返回哨兵错误而不是崩溃。
		unscoredOK := true
		for _, id := range seed.UnscoredEventIDs() {
			ev, gerr := reg.Get(id)
			if gerr != nil {
				unscoredOK = false
				continue
			}
			_, serr := scene.Score(ev, seed.Runs()[0])
			if !errors.Is(serr, model.ErrRubricMissing) {
				unscoredOK = false
			}
		}
		add("未配置细则的赛项返回哨兵错误", unscoredOK, "")

		tallies, skipped, cerr := score.ComputeAll(reg.List(), seed.Runs())
		add("全场计分不中断", cerr == nil, note(cerr))
		add("未配置细则的赛项被跳过", len(skipped) == len(seed.UnscoredEventIDs()), "")

		rankOK := true
		for _, t := range tallies {
			standings := score.Rank(t, seed.RobotTeam())
			if verr := score.Verify(t, standings); verr != nil {
				rankOK = false
			}
		}
		add("排名与计分一致", rankOK, "")

		// 一次调用超时不得影响后续调用。
		client := gateway.NewClient(seed.JudgeChannel())
		orc := judge.NewOrchestrator(client)
		attempts := judge.BuildAttempts(seed.JudgeRunIDs(3),
			30*time.Millisecond, 2*time.Second, 2*time.Second, 5*time.Millisecond)
		outcomes, berr := orc.RunBatch(context.Background(), attempts)
		client.Close()
		add("批量判分编排可执行", berr == nil, note(berr))
		add("一次超时不影响后续调用",
			orc.Summarise(outcomes).Failures == judge.ExpectedFailures(attempts), "")

		add("参赛规模统计", report.Scale(r, reg).Robots == len(seed.Robots()), "")
	}

	failed := 0
	for _, c := range checks {
		if !c.OK {
			failed++
		}
	}
	sort.SliceStable(checks, func(i, j int) bool { return checks[i].Name < checks[j].Name })
	if eerr := a.emit(map[string]any{
		"checks": checks,
		"passed": len(checks) - failed,
		"failed": failed,
		"ok":     failed == 0,
	}); eerr != nil {
		return ExitUsage, eerr
	}
	if failed > 0 {
		return ExitDataIssue, fmt.Errorf("自检未通过: %d 项失败", failed)
	}
	return ExitOK, nil
}
