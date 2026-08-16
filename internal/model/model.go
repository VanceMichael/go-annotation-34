// Package model 定义世界人形机器人运动会赛程编排与场景赛计分平台的领域模型。
//
// 平台覆盖参赛队与机器人登记、赛项与评分细则设置、场景赛判分编排、
// 计分与排名，以及裁判通道调用。
package model

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Discipline 表示赛项类型。
type Discipline string

const (
	// DisciplineSprint 竞速。
	DisciplineSprint Discipline = "sprint"
	// DisciplineObstacle 障碍穿越。
	DisciplineObstacle Discipline = "obstacle"
	// DisciplineManipulation 精细操作。
	DisciplineManipulation Discipline = "manipulation"
	// DisciplineScene 场景赛。
	DisciplineScene Discipline = "scene"
	// DisciplineFreestyle 自由展示。
	DisciplineFreestyle Discipline = "freestyle"
)

// AllDisciplines 返回全部赛项类型。
func AllDisciplines() []Discipline {
	return []Discipline{
		DisciplineSprint, DisciplineObstacle, DisciplineManipulation,
		DisciplineScene, DisciplineFreestyle,
	}
}

// DisplayName 返回赛项类型中文名。
func (d Discipline) DisplayName() string {
	switch d {
	case DisciplineSprint:
		return "竞速"
	case DisciplineObstacle:
		return "障碍穿越"
	case DisciplineManipulation:
		return "精细操作"
	case DisciplineScene:
		return "场景赛"
	case DisciplineFreestyle:
		return "自由展示"
	default:
		return string(d)
	}
}

// ParseDiscipline 解析赛项类型代码。
func ParseDiscipline(s string) (Discipline, error) {
	v := Discipline(strings.ToLower(strings.TrimSpace(s)))
	for _, d := range AllDisciplines() {
		if v == d {
			return v, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownDiscipline, s)
}

// RobotClass 表示机器人级别。
type RobotClass string

const (
	// ClassMicro 微型，身高不足 0.8 米。
	ClassMicro RobotClass = "micro"
	// ClassHalf 半尺寸，身高 0.8 至 1.3 米。
	ClassHalf RobotClass = "half"
	// ClassFull 全尺寸，身高超过 1.3 米。
	ClassFull RobotClass = "full"
)

// AllRobotClasses 返回全部机器人级别。
func AllRobotClasses() []RobotClass {
	return []RobotClass{ClassMicro, ClassHalf, ClassFull}
}

// DisplayName 返回机器人级别中文名。
func (c RobotClass) DisplayName() string {
	switch c {
	case ClassMicro:
		return "微型"
	case ClassHalf:
		return "半尺寸"
	case ClassFull:
		return "全尺寸"
	default:
		return string(c)
	}
}

// ParseRobotClass 解析机器人级别代码。
func ParseRobotClass(s string) (RobotClass, error) {
	v := RobotClass(strings.ToLower(strings.TrimSpace(s)))
	for _, c := range AllRobotClasses() {
		if v == c {
			return v, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownRobotClass, s)
}

// Criterion 表示场景赛的一个评分维度。
type Criterion string

const (
	// CriterionCompletion 任务完成度。
	CriterionCompletion Criterion = "completion"
	// CriterionEfficiency 完成效率。
	CriterionEfficiency Criterion = "efficiency"
	// CriterionStability 行走与操作稳定性。
	CriterionStability Criterion = "stability"
	// CriterionSafety 安全规范。
	CriterionSafety Criterion = "safety"
	// CriterionAutonomy 自主决策程度。
	CriterionAutonomy Criterion = "autonomy"
)

// AllCriteria 返回全部评分维度。
func AllCriteria() []Criterion {
	return []Criterion{
		CriterionCompletion, CriterionEfficiency, CriterionStability,
		CriterionSafety, CriterionAutonomy,
	}
}

// DisplayName 返回评分维度中文名。
func (c Criterion) DisplayName() string {
	switch c {
	case CriterionCompletion:
		return "任务完成度"
	case CriterionEfficiency:
		return "完成效率"
	case CriterionStability:
		return "稳定性"
	case CriterionSafety:
		return "安全规范"
	case CriterionAutonomy:
		return "自主决策"
	default:
		return string(c)
	}
}

// ParseCriterion 解析评分维度代码。
func ParseCriterion(s string) (Criterion, error) {
	v := Criterion(strings.ToLower(strings.TrimSpace(s)))
	for _, c := range AllCriteria() {
		if v == c {
			return v, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownCriterion, s)
}

// Team 表示一支参赛队。
type Team struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Region  string `json:"region"`
	Contact string `json:"contact"`
	Active  bool   `json:"active"`
}

// Validate 校验参赛队登记。
func (t Team) Validate() error {
	if strings.TrimSpace(t.ID) == "" {
		return fmt.Errorf("%w: 参赛队编号为空", ErrInvalidTeam)
	}
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("%w: 参赛队 %s 缺少队名", ErrInvalidTeam, t.ID)
	}
	if strings.TrimSpace(t.Region) == "" {
		return fmt.Errorf("%w: 参赛队 %s 缺少赛区", ErrInvalidTeam, t.ID)
	}
	return nil
}

// Robot 表示一台参赛机器人。
type Robot struct {
	ID     string     `json:"id"`
	TeamID string     `json:"team_id"`
	Name   string     `json:"name"`
	Class  RobotClass `json:"class"`
	// HeightM 是身高，单位米。
	HeightM float64 `json:"height_m"`
	// MassKG 是整机质量，单位千克。
	MassKG float64 `json:"mass_kg"`
	// DOF 是自由度数量。
	DOF int `json:"dof"`
}

// Validate 校验机器人登记。
func (r Robot) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("%w: 机器人编号为空", ErrInvalidRobot)
	}
	if strings.TrimSpace(r.TeamID) == "" {
		return fmt.Errorf("%w: 机器人 %s 缺少参赛队", ErrInvalidRobot, r.ID)
	}
	if _, err := ParseRobotClass(string(r.Class)); err != nil {
		return fmt.Errorf("%w: 机器人 %s 级别非法", ErrInvalidRobot, r.ID)
	}
	if r.HeightM <= 0 {
		return fmt.Errorf("%w: 机器人 %s 身高必须为正", ErrInvalidRobot, r.ID)
	}
	if r.MassKG <= 0 {
		return fmt.Errorf("%w: 机器人 %s 质量必须为正", ErrInvalidRobot, r.ID)
	}
	if r.DOF <= 0 {
		return fmt.Errorf("%w: 机器人 %s 自由度必须为正", ErrInvalidRobot, r.ID)
	}
	return nil
}

// ClassForHeight 依据身高判定机器人级别。
func ClassForHeight(heightM float64) RobotClass {
	switch {
	case heightM >= 1.3:
		return ClassFull
	case heightM >= 0.8:
		return ClassHalf
	default:
		return ClassMicro
	}
}

// Marks 是一次跑分在各评分维度上的原始得分，取值范围 0 至 100。
type Marks map[Criterion]float64

// Validate 校验原始得分。
func (m Marks) Validate() error {
	if len(m) == 0 {
		return fmt.Errorf("%w: 缺少任何维度得分", ErrInvalidRun)
	}
	for c, v := range m {
		if _, err := ParseCriterion(string(c)); err != nil {
			return err
		}
		if v < 0 || v > 100 {
			return fmt.Errorf("%w: 维度 %s 得分 %.2f 越界", ErrInvalidRun, c, v)
		}
	}
	return nil
}

// Run 表示一次场景赛跑分。
type Run struct {
	ID      string `json:"id"`
	EventID string `json:"event_id"`
	RobotID string `json:"robot_id"`
	TeamID  string `json:"team_id"`
	// Attempt 是第几次尝试，从 1 开始。
	Attempt int   `json:"attempt"`
	Marks   Marks `json:"marks"`
	// Penalty 是扣分，非负。
	Penalty float64 `json:"penalty"`
	// Retired 报告该次跑分是否中途退赛。
	Retired bool      `json:"retired"`
	StartAt time.Time `json:"start_at"`
	// DurationS 是完成用时，单位秒。
	DurationS float64 `json:"duration_s"`
}

// Validate 校验跑分记录。
func (r Run) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("%w: 跑分编号为空", ErrInvalidRun)
	}
	if strings.TrimSpace(r.EventID) == "" {
		return fmt.Errorf("%w: 跑分 %s 缺少赛项", ErrInvalidRun, r.ID)
	}
	if strings.TrimSpace(r.RobotID) == "" {
		return fmt.Errorf("%w: 跑分 %s 缺少机器人", ErrInvalidRun, r.ID)
	}
	if r.Attempt <= 0 {
		return fmt.Errorf("%w: 跑分 %s 尝试序号必须为正", ErrInvalidRun, r.ID)
	}
	if r.Penalty < 0 {
		return fmt.Errorf("%w: 跑分 %s 扣分不得为负", ErrInvalidRun, r.ID)
	}
	if r.DurationS < 0 {
		return fmt.Errorf("%w: 跑分 %s 用时不得为负", ErrInvalidRun, r.ID)
	}
	return r.Marks.Validate()
}

// SortRuns 按赛项、机器人与尝试序号排序，保证输出稳定。
func SortRuns(items []Run) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].EventID != items[j].EventID {
			return items[i].EventID < items[j].EventID
		}
		if items[i].RobotID != items[j].RobotID {
			return items[i].RobotID < items[j].RobotID
		}
		return items[i].Attempt < items[j].Attempt
	})
}

// SortTeams 按参赛队编号排序。
func SortTeams(items []Team) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].ID < items[j].ID })
}
