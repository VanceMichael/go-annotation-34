package judge_test

import (
	"context"
	"testing"
	"time"

	"roboarena/internal/gateway"
	"roboarena/internal/judge"
	"roboarena/internal/seed"
)

func newOrchestrator(t *testing.T) (*judge.Orchestrator, func()) {
	t.Helper()
	c := gateway.NewClient(seed.JudgeChannel())
	return judge.NewOrchestrator(c), c.Close
}

func TestRunBatchGivesEachAttemptItsOwnTimeout(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	attempts := judge.BuildAttempts(seed.JudgeRunIDs(4),
		50*time.Millisecond, 3*time.Second, // 首次超时 50ms，后续 3s
		2*time.Second, 10*time.Millisecond) // 首次耗时 2s，后续 10ms

	outcomes, err := orc.RunBatch(context.Background(), attempts)
	if err != nil {
		t.Fatalf("批量判分不应整体失败: %v", err)
	}
	if len(outcomes) != 4 {
		t.Fatalf("应有 4 条结果, 实际 %d", len(outcomes))
	}
	if outcomes[0].OK {
		t.Fatal("首次调用通道耗时超过其超时, 应当中止")
	}
	if !outcomes[0].TimedOut {
		t.Fatalf("首次调用应被判定为超时中止: %+v", outcomes[0])
	}
	for _, x := range outcomes[1:] {
		if !x.OK {
			t.Fatalf("第 %d 次调用超时充足, 应当成功, 实际失败: %s", x.No, x.Message)
		}
		if x.TimeoutMS != 3000 {
			t.Fatalf("第 %d 次调用的超时应为 3000ms, 实际 %dms", x.No, x.TimeoutMS)
		}
	}
}

func TestRunBatchRecoversAfterFirstTimeout(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	attempts := judge.BuildAttempts(seed.JudgeRunIDs(3),
		30*time.Millisecond, 2*time.Second,
		1*time.Second, 5*time.Millisecond)

	outcomes, err := orc.RunBatch(context.Background(), attempts)
	if err != nil {
		t.Fatalf("批量判分不应整体失败: %v", err)
	}
	sum := orc.Summarise(outcomes)
	want := judge.ExpectedFailures(attempts)
	if sum.Failures != want {
		t.Fatalf("失败次数应为 %d, 实际 %d（超时中止 %d 次）；首次超时不应影响后续调用",
			want, sum.Failures, sum.TimedOut)
	}
	if sum.OKCount != len(attempts)-want {
		t.Fatalf("成功次数应为 %d, 实际 %d", len(attempts)-want, sum.OKCount)
	}
}

func TestRunBatchFirstTimeoutDoesNotShortenLater(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	// 后续调用的通道耗时明显长于首次调用的超时，但仍在自身超时之内。
	attempts := judge.BuildAttempts(seed.JudgeRunIDs(3),
		20*time.Millisecond, 2*time.Second,
		500*time.Millisecond, 120*time.Millisecond)

	outcomes, err := orc.RunBatch(context.Background(), attempts)
	if err != nil {
		t.Fatalf("批量判分不应整体失败: %v", err)
	}
	for _, x := range outcomes[1:] {
		if !x.OK {
			t.Fatalf("第 %d 次调用耗时 120ms、超时 2s, 应当成功, 实际失败: %s", x.No, x.Message)
		}
		if x.ElapsedMS < 100 {
			t.Fatalf("第 %d 次调用应实际等待约 120ms, 实际 %dms", x.No, x.ElapsedMS)
		}
	}
}

func TestRunBatchAllSucceedWithAmpleTimeouts(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	attempts := judge.BuildAttempts(seed.JudgeRunIDs(5),
		2*time.Second, 2*time.Second,
		5*time.Millisecond, 5*time.Millisecond)

	outcomes, err := orc.RunBatch(context.Background(), attempts)
	if err != nil {
		t.Fatalf("批量判分不应失败: %v", err)
	}
	sum := orc.Summarise(outcomes)
	if sum.Failures != 0 {
		t.Fatalf("超时充足时不应有失败, 实际 %d 次: %s", sum.Failures, judge.FirstFailure(outcomes))
	}
	if sum.ChannelCalls != int64(len(attempts)) {
		t.Fatalf("通道应收到 %d 次请求, 实际 %d", len(attempts), sum.ChannelCalls)
	}
}

func TestRunBatchEveryAttemptReachesChannel(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	attempts := judge.BuildAttempts(seed.JudgeRunIDs(4),
		30*time.Millisecond, 2*time.Second,
		1*time.Second, 5*time.Millisecond)

	if _, err := orc.RunBatch(context.Background(), attempts); err != nil {
		t.Fatalf("批量判分不应整体失败: %v", err)
	}
	if got := orc.Client().Calls(); got != int64(len(attempts)) {
		t.Fatalf("每次调用都应到达通道: 期望 %d 次, 实际 %d 次", len(attempts), got)
	}
}

func TestRunOneHonoursCallerTimeout(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	out := orc.RunOne(context.Background(), judge.Attempt{
		No: 1, RunID: "RUN-001", Timeout: 40 * time.Millisecond, Latency: 2 * time.Second,
	})
	if out.OK {
		t.Fatal("超时应当中止")
	}
	if !out.TimedOut {
		t.Fatalf("应判定为超时中止: %+v", out)
	}
	if out.ElapsedMS > 1000 {
		t.Fatalf("应在超时时刻附近返回, 实际耗时 %dms", out.ElapsedMS)
	}
}

func TestRunOneSucceedsWithinTimeout(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	out := orc.RunOne(context.Background(), judge.Attempt{
		No: 1, RunID: "RUN-001", Timeout: 2 * time.Second, Latency: 5 * time.Millisecond,
	})
	if !out.OK {
		t.Fatalf("超时充足应当成功: %s", out.Message)
	}
	if out.SerialNo == "" {
		t.Fatal("成功时应返回判分流水号")
	}
}

func TestRunBatchRespectsCancelledParentContext(t *testing.T) {
	orc, done := newOrchestrator(t)
	defer done()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	attempts := judge.BuildAttempts(seed.JudgeRunIDs(2),
		time.Second, time.Second, 10*time.Millisecond, 10*time.Millisecond)
	outcomes, err := orc.RunBatch(ctx, attempts)
	if err == nil {
		t.Fatal("父 context 已取消时应当报错")
	}
	for _, x := range outcomes {
		if x.OK {
			t.Fatalf("父 context 已取消时第 %d 次调用不应成功", x.No)
		}
	}
}

func TestExpectedFailuresCountsSlowAttempts(t *testing.T) {
	attempts := judge.BuildAttempts(seed.JudgeRunIDs(3),
		10*time.Millisecond, time.Second, time.Second, time.Millisecond)
	if got := judge.ExpectedFailures(attempts); got != 1 {
		t.Fatalf("只有首次调用应当失败, 实际预期 %d 次", got)
	}
}

func TestClassifyReportsTimedOutAttempt(t *testing.T) {
	outcomes := []judge.Outcome{
		{No: 1, OK: true},
		{No: 2, OK: false, TimedOut: true, ElapsedMS: 50},
	}
	if err := judge.Classify(outcomes); err == nil {
		t.Fatal("存在超时中止的调用时应返回错误")
	}
	if err := judge.Classify([]judge.Outcome{{No: 1, OK: true}}); err != nil {
		t.Fatalf("全部成功时不应返回错误: %v", err)
	}
}
