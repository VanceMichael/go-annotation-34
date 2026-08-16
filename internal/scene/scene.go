// Package scene 负责赛项设置、评分细则与单次跑分的计分。
package scene

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"roboarena/internal/model"
)

// Rubric 是场景赛评分细则。
type Rubric struct {
	// Weights 是各评分维度权重，合计必须为 100。
	Weights map[model.Criterion]int `json:"weights"`
	// PenaltyCap 是单次跑分的扣分上限。
	PenaltyCap float64 `json:"penalty_cap"`
}

// Validate 校验评分细则。
func (r *Rubric) Validate() error {
	if len(r.Weights) == 0 {
		return fmt.Errorf("%w: 未设置任何维度权重", model.ErrRubricInvalid)
	}
	sum := 0
	for c, w := range r.Weights {
		if _, err := model.ParseCriterion(string(c)); err != nil {
			return err
		}
		if w <= 0 {
			return fmt.Errorf("%w: 维度 %s 权重必须为正", model.ErrRubricInvalid, c)
		}
		sum += w
	}
	if sum != 100 {
		return fmt.Errorf("%w: 权重合计 %d, 期望 100", model.ErrRubricInvalid, sum)
	}
	if r.PenaltyCap < 0 {
		return fmt.Errorf("%w: 扣分上限不得为负", model.ErrRubricInvalid)
	}
	return nil
}

// Weight 返回某维度的权重，未设置的维度返回 0。
func (r *Rubric) Weight(c model.Criterion) int {
	return r.Weights[c]
}

// Criteria 返回细则覆盖的维度，按固定顺序输出。
func (r *Rubric) Criteria() []model.Criterion {
	out := make([]model.Criterion, 0, len(r.Weights))
	for _, c := range model.AllCriteria() {
		if _, ok := r.Weights[c]; ok {
			out = append(out, c)
		}
	}
	return out
}

// Event 表示一个赛项。
type Event struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Discipline model.Discipline `json:"discipline"`
	Class      model.RobotClass `json:"class"`
	// Rubric 是该赛项的评分细则。
	//
	// 竞速与自由展示等不按维度打分的赛项没有评分细则，该字段为 nil。
	Rubric *Rubric `json:"rubric,omitempty"`
	// Attempts 是每台机器人允许的尝试次数。
	Attempts int `json:"attempts"`
}

// Validate 校验赛项设置。
func (e Event) Validate() error {
	if strings.TrimSpace(e.ID) == "" {
		return fmt.Errorf("%w: 赛项编号为空", model.ErrInvalidEvent)
	}
	if strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("%w: 赛项 %s 缺少名称", model.ErrInvalidEvent, e.ID)
	}
	if _, err := model.ParseDiscipline(string(e.Discipline)); err != nil {
		return fmt.Errorf("%w: 赛项 %s 类型非法", model.ErrInvalidEvent, e.ID)
	}
	if _, err := model.ParseRobotClass(string(e.Class)); err != nil {
		return fmt.Errorf("%w: 赛项 %s 级别非法", model.ErrInvalidEvent, e.ID)
	}
	if e.Attempts <= 0 {
		return fmt.Errorf("%w: 赛项 %s 尝试次数必须为正", model.ErrInvalidEvent, e.ID)
	}
	if e.Rubric != nil {
		if err := e.Rubric.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Scored 报告该赛项是否按维度评分细则计分。
func (e Event) Scored() bool {
	return e.Rubric != nil
}

// Result 是一次跑分的计分结果。
type Result struct {
	RunID   string `json:"run_id"`
	EventID string `json:"event_id"`
	RobotID string `json:"robot_id"`
	TeamID  string `json:"team_id"`
	// Raw 是各维度加权后的原始分。
	Raw float64 `json:"raw"`
	// Penalty 是受上限约束后的实际扣分。
	Penalty float64 `json:"penalty"`
	// Final 是最终得分，不低于 0。
	Final float64 `json:"final"`
	// Counted 报告该次跑分是否计入成绩。
	Counted bool `json:"counted"`
	// Breakdown 是各维度的加权贡献。
	Breakdown map[string]float64 `json:"breakdown"`
}

func round2(v float64) float64 {
	if v < 0 {
		return -round2(-v)
	}
	return float64(int64(v*100+0.5)) / 100
}

// Score 按赛项评分细则计算一次场景赛跑分的成绩。
//
// 未配置评分细则的赛项返回 model.ErrRubricMissing，调用方据此跳过该赛项，
// 不得因为缺少细则而中断整场计分。
func Score(ev Event, run model.Run) (Result, error) {
	if err := run.Validate(); err != nil {
		return Result{}, err
	}
	if ev.Rubric == nil {
		return Result{}, fmt.Errorf("%w: 赛项 %s（%s）",
			model.ErrRubricMissing, ev.ID, ev.Discipline.DisplayName())
	}
	if err := ev.Rubric.Validate(); err != nil {
		return Result{}, err
	}

	raw := 0.0
	breakdown := make(map[string]float64, len(ev.Rubric.Weights))
	for _, c := range ev.Rubric.Criteria() {
		w := ev.Rubric.Weight(c)
		part := run.Marks[c] * float64(w) / 100
		breakdown[string(c)] = round2(part)
		raw += part
	}

	penalty := run.Penalty
	if penalty > ev.Rubric.PenaltyCap {
		penalty = ev.Rubric.PenaltyCap
	}
	final := raw - penalty
	if final < 0 {
		final = 0
	}

	return Result{
		RunID:     run.ID,
		EventID:   run.EventID,
		RobotID:   run.RobotID,
		TeamID:    run.TeamID,
		Raw:       round2(raw),
		Penalty:   round2(penalty),
		Final:     round2(final),
		Counted:   !run.Retired,
		Breakdown: breakdown,
	}, nil
}

// Registry 是赛项台账。
type Registry struct {
	mu    sync.RWMutex
	byID  map[string]Event
	order []string
}

// NewRegistry 构造赛项台账。
func NewRegistry() *Registry {
	return &Registry{byID: make(map[string]Event)}
}

// Add 登记一个赛项。
func (r *Registry) Add(e Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.byID[e.ID]; !dup {
		r.order = append(r.order, e.ID)
	}
	r.byID[e.ID] = e
	return nil
}

// AddAll 批量登记赛项。
func (r *Registry) AddAll(items []Event) error {
	for _, e := range items {
		if err := r.Add(e); err != nil {
			return err
		}
	}
	return nil
}

// Get 按赛项编号查询。
func (r *Registry) Get(id string) (Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.byID[id]
	if !ok {
		return Event{}, fmt.Errorf("%w: %s", model.ErrEventNotFound, id)
	}
	return e, nil
}

// List 按登记顺序返回全部赛项。
func (r *Registry) List() []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Event, 0, len(r.byID))
	for _, id := range r.order {
		out = append(out, r.byID[id])
	}
	return out
}

// ScoredEvents 返回按维度细则计分的赛项编号。
func (r *Registry) ScoredEvents() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.byID))
	for id, e := range r.byID {
		if e.Scored() {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// CheckClass 校验机器人级别是否与赛项要求一致。
func CheckClass(ev Event, robot model.Robot) error {
	if robot.Class != ev.Class {
		return fmt.Errorf("%w: 赛项 %s 要求%s, 机器人 %s 为%s",
			model.ErrClassMismatch, ev.ID, ev.Class.DisplayName(),
			robot.ID, robot.Class.DisplayName())
	}
	return nil
}

// Describe 返回赛项的单行描述。
func Describe(e Event) string {
	rubric := "无评分细则"
	if e.Rubric != nil {
		rubric = fmt.Sprintf("%d 个评分维度", len(e.Rubric.Weights))
	}
	return fmt.Sprintf("%s %s %s %s 尝试%d次 %s",
		e.ID, e.Name, e.Discipline.DisplayName(), e.Class.DisplayName(), e.Attempts, rubric)
}
