package gateway_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"roboarena/internal/gateway"
	"roboarena/internal/model"
)

func TestJudgeSucceedsWithinTimeout(t *testing.T) {
	c := gateway.NewClient("judge-test")
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	v, err := c.Judge(ctx, gateway.Request{RunID: "RUN-1", Latency: 5 * time.Millisecond})
	if err != nil {
		t.Fatalf("判分应当成功: %v", err)
	}
	if v.SerialNo == "" || !v.Confirmed {
		t.Fatalf("返回结论不完整: %+v", v)
	}
}

func TestJudgeHonoursCallerTimeout(t *testing.T) {
	c := gateway.NewClient("judge-test")
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.Judge(ctx, gateway.Request{RunID: "RUN-1", Latency: 3 * time.Second})
	elapsed := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("应返回 context.DeadlineExceeded, 得到 %v", err)
	}
	if elapsed > time.Second {
		t.Fatalf("应在超时时刻附近返回, 实际耗时 %v", elapsed)
	}
}

func TestJudgeHonoursCancel(t *testing.T) {
	c := gateway.NewClient("judge-test")
	defer c.Close()
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	_, err := c.Judge(ctx, gateway.Request{RunID: "RUN-1", Latency: 3 * time.Second})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("应返回 context.Canceled, 得到 %v", err)
	}
}

func TestJudgeAfterTimeoutStillWorksWithFreshContext(t *testing.T) {
	c := gateway.NewClient("judge-test")
	defer c.Close()

	shortCtx, cancelShort := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancelShort()
	if _, err := c.Judge(shortCtx, gateway.Request{RunID: "RUN-1", Latency: 2 * time.Second}); err == nil {
		t.Fatal("首次调用应当超时")
	}

	freshCtx, cancelFresh := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelFresh()
	if _, err := c.Judge(freshCtx, gateway.Request{RunID: "RUN-2", Latency: 5 * time.Millisecond}); err != nil {
		t.Fatalf("换用新 context 后应当成功: %v", err)
	}
}

func TestClosedChannelIsUnavailable(t *testing.T) {
	c := gateway.NewClient("judge-test")
	c.Close()
	if c.Alive() {
		t.Fatal("关闭后通道应不可用")
	}
	_, err := c.Judge(context.Background(), gateway.Request{RunID: "RUN-1"})
	if !errors.Is(err, model.ErrJudgeChannelUnavailable) {
		t.Fatalf("应返回 ErrJudgeChannelUnavailable, 得到 %v", err)
	}
}

func TestCallsCounted(t *testing.T) {
	c := gateway.NewClient("judge-test")
	defer c.Close()
	for i := 0; i < 3; i++ {
		if _, err := c.Judge(context.Background(),
			gateway.Request{RunID: "RUN-1", Latency: time.Millisecond}); err != nil {
			t.Fatalf("判分失败: %v", err)
		}
	}
	if got := c.Calls(); got != 3 {
		t.Fatalf("请求次数应为 3, 实际 %d", got)
	}
}

func TestProbeHonoursTimeout(t *testing.T) {
	c := gateway.NewClient("judge-test")
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := c.Probe(ctx, 2*time.Second); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("探测应返回 context.DeadlineExceeded, 得到 %v", err)
	}
	if err := c.Probe(context.Background(), time.Millisecond); err != nil {
		t.Fatalf("充足超时下探测应成功: %v", err)
	}
}
