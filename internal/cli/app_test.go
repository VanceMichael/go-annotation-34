package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"roboarena/internal/cli"
)

func run(t *testing.T, args ...string) (int, map[string]any, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := cli.Run(append([]string{"arenactl"}, args...), &out, &errOut)
	payload := map[string]any{}
	if s := strings.TrimSpace(out.String()); s != "" {
		if err := json.Unmarshal([]byte(s), &payload); err != nil {
			t.Fatalf("输出不是合法 JSON: %v\n%s", err, s)
		}
	}
	return code, payload, errOut.String()
}

func TestCLISelfcheckPasses(t *testing.T) {
	code, payload, stderr := run(t, "selfcheck")
	if code != cli.ExitOK {
		t.Fatalf("自检退出码应为 0, 实际 %d\n%s", code, stderr)
	}
	if payload["ok"] != true {
		t.Fatalf("自检应全部通过: %v", payload)
	}
}

func TestCLIScoreComputeSkipsUnscoredEvents(t *testing.T) {
	code, payload, stderr := run(t, "score", "compute")
	if code != cli.ExitOK {
		t.Fatalf("全场计分退出码应为 0, 实际 %d\n%s", code, stderr)
	}
	if payload["events_scored"] != float64(3) {
		t.Fatalf("应完成 3 个赛项的计分: %v", payload["events_scored"])
	}
	if payload["skipped"] != float64(2) {
		t.Fatalf("应跳过 2 个未配置细则的赛项: %v", payload["skipped"])
	}
	if payload["results"] == float64(0) {
		t.Fatalf("应产出计分结果: %v", payload)
	}
}

func TestCLIScoreComputeUnscoredEventIsDataIssue(t *testing.T) {
	code, payload, _ := run(t, "score", "compute", "--event", "E-SPRINT")
	if code != cli.ExitDataIssue {
		t.Fatalf("未配置细则的赛项退出码应为 %d, 实际 %d\n%v",
			cli.ExitDataIssue, code, payload)
	}
	if payload["scored"] != false {
		t.Fatalf("该赛项不应按维度计分: %v", payload)
	}
}

func TestCLIScoreComputeScoredEventSucceeds(t *testing.T) {
	code, payload, stderr := run(t, "score", "compute", "--event", "E-SCENE-A")
	if code != cli.ExitOK {
		t.Fatalf("计分赛项退出码应为 0, 实际 %d\n%s", code, stderr)
	}
	if payload["ok"] != true {
		t.Fatalf("计分应当成功: %v", payload)
	}
}

func TestCLIScoreRankSucceeds(t *testing.T) {
	code, payload, stderr := run(t, "score", "rank", "--event", "E-SCENE-B")
	if code != cli.ExitOK {
		t.Fatalf("排名退出码应为 0, 实际 %d\n%s", code, stderr)
	}
	if payload["ok"] != true {
		t.Fatalf("排名应当成功: %v", payload)
	}
}

func TestCLIJudgeBatchOnlyFirstAttemptFails(t *testing.T) {
	code, payload, stderr := run(t, "judge", "batch",
		"--runs", "4", "--first-timeout", "50ms", "--rest-timeout", "3s",
		"--first-latency", "2s", "--rest-latency", "10ms")
	if code != cli.ExitOK {
		t.Fatalf("批量判分退出码应为 0, 实际 %d\n%s", code, stderr)
	}
	if payload["expected_failures"] != float64(1) {
		t.Fatalf("预期失败次数应为 1: %v", payload["expected_failures"])
	}
	summary, ok := payload["summary"].(map[string]any)
	if !ok {
		t.Fatalf("缺少汇总: %v", payload)
	}
	if summary["failures"] != float64(1) {
		t.Fatalf("实际失败次数应为 1: %v", summary["failures"])
	}
	if summary["ok_count"] != float64(3) {
		t.Fatalf("成功次数应为 3: %v", summary["ok_count"])
	}
}

func TestCLIJudgeBatchAllSucceedWithAmpleTimeout(t *testing.T) {
	code, payload, stderr := run(t, "judge", "batch",
		"--runs", "3", "--first-timeout", "2s", "--rest-timeout", "2s",
		"--first-latency", "5ms", "--rest-latency", "5ms")
	if code != cli.ExitOK {
		t.Fatalf("退出码应为 0, 实际 %d\n%s", code, stderr)
	}
	summary := payload["summary"].(map[string]any)
	if summary["failures"] != float64(0) {
		t.Fatalf("超时充足时不应有失败: %v", summary)
	}
}

func TestCLIEventListAndShow(t *testing.T) {
	code, payload, stderr := run(t, "event", "list")
	if code != cli.ExitOK {
		t.Fatalf("赛项列表退出码应为 0, 实际 %d\n%s", code, stderr)
	}
	if payload["count"] != float64(5) {
		t.Fatalf("赛项数应为 5: %v", payload["count"])
	}
	code, payload, _ = run(t, "event", "show", "--event", "E-SPRINT")
	if code != cli.ExitOK {
		t.Fatalf("赛项详情退出码应为 0, 实际 %d", code)
	}
	if payload["scored"] != false {
		t.Fatalf("E-SPRINT 不应按维度计分: %v", payload)
	}
}

func TestCLIUnknownEventNotFound(t *testing.T) {
	code, _, _ := run(t, "event", "show", "--event", "E-NOPE")
	if code != cli.ExitNotFound {
		t.Fatalf("不存在的赛项退出码应为 %d, 实际 %d", cli.ExitNotFound, code)
	}
}

func TestCLIReportsSucceed(t *testing.T) {
	for _, sub := range []string{"schedule", "medals", "scale"} {
		code, payload, stderr := run(t, "report", sub)
		if code != cli.ExitOK {
			t.Fatalf("report %s 退出码应为 0, 实际 %d\n%s", sub, code, stderr)
		}
		if len(payload) == 0 {
			t.Fatalf("report %s 应有输出", sub)
		}
	}
}

func TestCLITeamAndRobotList(t *testing.T) {
	code, payload, _ := run(t, "team", "list")
	if code != cli.ExitOK || payload["count"] != float64(5) {
		t.Fatalf("参赛队列表异常: %d %v", code, payload)
	}
	code, payload, _ = run(t, "robot", "list")
	if code != cli.ExitOK || payload["count"] != float64(6) {
		t.Fatalf("机器人列表异常: %d %v", code, payload)
	}
}

func TestCLIInvalidRunsIsInvalidArg(t *testing.T) {
	code, _, _ := run(t, "judge", "batch", "--runs", "0")
	if code != cli.ExitInvalidArg {
		t.Fatalf("runs 为 0 退出码应为 %d, 实际 %d", cli.ExitInvalidArg, code)
	}
}
