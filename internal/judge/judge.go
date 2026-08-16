// Package judge 编排场景赛判分：逐次向裁判通道提交跑分并汇总结论。
package judge

import (
	"context"
	"errors"
	"fmt"
	"time"

	"roboarena/internal/gateway"
	"roboarena/internal/model"
)

// Attempt 描述批量判分中的一次调用。
type Attempt struct {
	// No 是本批次内的序号，从 1 开始。
	No int `json:"no"`
	// RunID 是被判分的跑分编号。
	RunID string `json:"run_id"`
	// Timeout 是调用方为该次调用设定的超时。
	Timeout time.Duration `json:"-"`
	// Latency 是该次调用在通道侧的处理耗时。
	Latency time.Duration `json:"-"`
}

// Outcome 是一次调用的结果。
type Outcome struct {
	No    int    `json:"no"`
	RunID string `json:"run_id"`
	// TimeoutMS 是该次调用设定的超时毫秒数。
	TimeoutMS int64 `json:"timeout_ms"`
	// ElapsedMS 是该次调用实际耗时毫秒数。
	ElapsedMS int64 `json:"elapsed_ms"`
	OK        bool  `json:"ok"`
	// TimedOut 报告该次调用是否因超时或取消而中止。
	TimedOut bool   `json:"timed_out"`
	SerialNo string `json:"serial_no,omitempty"`
	Message  string `json:"message,omitempty"`
}

// Orchestrator 逐次编排判分调用。
type Orchestrator struct {
	client *gateway.Client
}

// NewOrchestrator 构造判分编排器。
func NewOrchestrator(c *gateway.Client) *Orchestrator {
	return &Orchestrator{client: c}
}

// Client 返回底层裁判通道客户端。
func (o *Orchestrator) Client() *gateway.Client {
	return o.client
}

// RunOne 提交一次判分调用。
func (o *Orchestrator) RunOne(ctx context.Context, a Attempt) Outcome {
	callCtx, cancel := context.WithTimeout(ctx, a.Timeout)
	defer cancel()

	start := time.Now()
	v, err := o.client.Judge(callCtx, gateway.Request{RunID: a.RunID, Latency: a.Latency})
	elapsed := time.Since(start)

	out := Outcome{
		No:        a.No,
		RunID:     a.RunID,
		TimeoutMS: a.Timeout.Milliseconds(),
		ElapsedMS: elapsed.Milliseconds(),
	}
	if err != nil {
		out.OK = false
		out.TimedOut = errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
		out.Message = err.Error()
		return out
	}
	out.OK = true
	out.SerialNo = v.SerialNo
	return out
}

// RunBatch 依次编排一批判分调用。
//
// 每次调用都必须使用该次调用自己的超时派生独立的 context：
// 某一次调用超时或被取消，不得影响本批次中后续调用的可用超时。
func (o *Orchestrator) RunBatch(ctx context.Context, attempts []Attempt) ([]Outcome, error) {
	out := make([]Outcome, 0, len(attempts))
	for _, a := range attempts {
		callCtx, cancel := context.WithTimeout(ctx, a.Timeout)

		start := time.Now()
		v, err := o.client.Judge(callCtx, gateway.Request{RunID: a.RunID, Latency: a.Latency})
		elapsed := time.Since(start)
		cancel()

		res := Outcome{
			No:        a.No,
			RunID:     a.RunID,
			TimeoutMS: a.Timeout.Milliseconds(),
			ElapsedMS: elapsed.Milliseconds(),
		}
		if err != nil {
			res.OK = false
			res.TimedOut = errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
			res.Message = err.Error()
		} else {
			res.OK = true
			res.SerialNo = v.SerialNo
		}
		out = append(out, res)
	}

	if err := ctx.Err(); err != nil {
		return out, fmt.Errorf("批量判分被调用方中止: %w", err)
	}
	return out, nil
}

// Summary 汇总一批判分结果。
type Summary struct {
	Attempts int `json:"attempts"`
	OKCount  int `json:"ok_count"`
	Failures int `json:"failures"`
	// TimedOut 是因超时或取消而中止的调用次数。
	TimedOut int `json:"timed_out"`
	// ChannelCalls 是裁判通道实际收到的请求次数。
	ChannelCalls int64 `json:"channel_calls"`
}

// Summarise 汇总判分结果。
func (o *Orchestrator) Summarise(outcomes []Outcome) Summary {
	s := Summary{Attempts: len(outcomes), ChannelCalls: o.client.Calls()}
	for _, x := range outcomes {
		if x.OK {
			s.OKCount++
			continue
		}
		s.Failures++
		if x.TimedOut {
			s.TimedOut++
		}
	}
	return s
}

// FirstFailure 返回首个失败调用的错误信息，全部成功时返回空串。
func FirstFailure(outcomes []Outcome) string {
	for _, x := range outcomes {
		if !x.OK {
			return x.Message
		}
	}
	return ""
}

// BuildAttempts 按「首次调用与后续调用分别设定超时与通道耗时」构造一批调用。
//
// 首次调用通常故意让通道耗时超过其超时，用于演练超时中止；
// 后续调用的超时充足，应当全部成功。
func BuildAttempts(runIDs []string, firstTimeout, restTimeout, firstLatency, restLatency time.Duration) []Attempt {
	out := make([]Attempt, 0, len(runIDs))
	for i, id := range runIDs {
		a := Attempt{No: i + 1, RunID: id, Timeout: restTimeout, Latency: restLatency}
		if i == 0 {
			a.Timeout = firstTimeout
			a.Latency = firstLatency
		}
		out = append(out, a)
	}
	return out
}

// ExpectedFailures 返回一批调用中预期会失败的次数。
//
// 只有通道耗时不小于自身超时的调用才应当失败。
func ExpectedFailures(attempts []Attempt) int {
	n := 0
	for _, a := range attempts {
		if a.Latency >= a.Timeout {
			n++
		}
	}
	return n
}

// Classify 把判分错误映射为哨兵错误，供调用方判定。
func Classify(outcomes []Outcome) error {
	for _, x := range outcomes {
		if x.OK || !x.TimedOut {
			continue
		}
		return fmt.Errorf("%w: 第 %d 次调用在 %dms 后中止",
			model.ErrJudgeChannelThrottled, x.No, x.ElapsedMS)
	}
	return nil
}
