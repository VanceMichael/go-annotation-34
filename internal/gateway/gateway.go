// Package gateway 是裁判通道客户端。
package gateway

import (
	"context"
	"fmt"
	"sync"
	"time"

	"roboarena/internal/model"
)

// Request 是一次判分请求。
type Request struct {
	RunID string
	// Latency 是该次请求在通道侧的处理耗时。
	Latency time.Duration
}

// Verdict 是裁判通道返回的判分结论。
type Verdict struct {
	RunID    string `json:"run_id"`
	SerialNo string `json:"serial_no"`
	// Confirmed 报告该次跑分是否被裁判确认。
	Confirmed bool `json:"confirmed"`
}

// Client 是裁判通道客户端。
//
// 提交判分请求时接受调用方的 context：调用方设定的超时到达或调用被取消时，
// 必须立即返回可通过 errors.Is 判定的 context 错误。
type Client struct {
	mu      sync.Mutex
	channel string
	alive   bool
	seq     int64
	calls   int64
	// baseCtx 只用于通道整体关闭，不参与单次请求的生命周期控制。
	baseCtx context.Context
	stop    context.CancelFunc
}

// NewClient 构造裁判通道客户端。
func NewClient(channel string) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		channel: channel,
		alive:   true,
		baseCtx: ctx,
		stop:    cancel,
	}
}

// Channel 返回通道名。
func (c *Client) Channel() string {
	return c.channel
}

// Alive 报告通道是否可用。
func (c *Client) Alive() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.alive
}

// Close 关闭通道。
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.alive {
		c.alive = false
		c.stop()
	}
}

// Calls 返回已发起的请求次数。
func (c *Client) Calls() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

// wait 等待通道处理完成或调用方 context 结束。
func (c *Client) wait(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.baseCtx.Done():
		return fmt.Errorf("%w: 通道 %s 已关闭", model.ErrJudgeChannelUnavailable, c.channel)
	case <-timer.C:
		return nil
	}
}

// Judge 向裁判通道提交一次判分请求。
func (c *Client) Judge(ctx context.Context, req Request) (Verdict, error) {
	if !c.Alive() {
		return Verdict{}, fmt.Errorf("%w: 通道 %s 已关闭",
			model.ErrJudgeChannelUnavailable, c.channel)
	}
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()

	if err := c.wait(ctx, req.Latency); err != nil {
		return Verdict{}, fmt.Errorf("裁判通道判分 %s 中止: %w", req.RunID, err)
	}

	c.mu.Lock()
	c.seq++
	serial := fmt.Sprintf("%s-%06d", c.channel, c.seq)
	c.mu.Unlock()

	return Verdict{RunID: req.RunID, SerialNo: serial, Confirmed: true}, nil
}

// Probe 探测通道可用性。
func (c *Client) Probe(ctx context.Context, d time.Duration) error {
	if !c.Alive() {
		return fmt.Errorf("%w: 通道 %s 已关闭",
			model.ErrJudgeChannelUnavailable, c.channel)
	}
	if err := c.wait(ctx, d); err != nil {
		return fmt.Errorf("探测通道 %s 中止: %w", c.channel, err)
	}
	return nil
}
