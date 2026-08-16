// Package roster 负责参赛队与机器人登记。
package roster

import (
	"fmt"
	"sort"
	"sync"

	"roboarena/internal/model"
)

// Registry 是参赛队与机器人台账。
type Registry struct {
	mu         sync.RWMutex
	teams      map[string]model.Team
	teamOrder  []string
	robots     map[string]model.Robot
	robotOrder []string
}

// NewRegistry 构造台账。
func NewRegistry() *Registry {
	return &Registry{
		teams:  make(map[string]model.Team),
		robots: make(map[string]model.Robot),
	}
}

// AddTeam 登记一支参赛队。
func (r *Registry) AddTeam(t model.Team) error {
	if err := t.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.teams[t.ID]; !dup {
		r.teamOrder = append(r.teamOrder, t.ID)
	}
	r.teams[t.ID] = t
	return nil
}

// AddTeams 批量登记参赛队。
func (r *Registry) AddTeams(items []model.Team) error {
	for _, t := range items {
		if err := r.AddTeam(t); err != nil {
			return err
		}
	}
	return nil
}

// AddRobot 登记一台机器人。
//
// 机器人必须归属一支已登记的参赛队，且级别须与身高判定一致。
func (r *Registry) AddRobot(b model.Robot) error {
	if err := b.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.teams[b.TeamID]; !ok {
		return fmt.Errorf("%w: 机器人 %s 归属的参赛队 %s 未登记",
			model.ErrTeamNotFound, b.ID, b.TeamID)
	}
	if want := model.ClassForHeight(b.HeightM); want != b.Class {
		return fmt.Errorf("%w: 机器人 %s 身高 %.2f 米应为%s, 登记为%s",
			model.ErrInvalidRobot, b.ID, b.HeightM, want.DisplayName(), b.Class.DisplayName())
	}
	if _, dup := r.robots[b.ID]; !dup {
		r.robotOrder = append(r.robotOrder, b.ID)
	}
	r.robots[b.ID] = b
	return nil
}

// AddRobots 批量登记机器人。
func (r *Registry) AddRobots(items []model.Robot) error {
	for _, b := range items {
		if err := r.AddRobot(b); err != nil {
			return err
		}
	}
	return nil
}

// Team 按编号查询参赛队。
func (r *Registry) Team(id string) (model.Team, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.teams[id]
	if !ok {
		return model.Team{}, fmt.Errorf("%w: %s", model.ErrTeamNotFound, id)
	}
	return t, nil
}

// Robot 按编号查询机器人。
func (r *Registry) Robot(id string) (model.Robot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.robots[id]
	if !ok {
		return model.Robot{}, fmt.Errorf("%w: %s", model.ErrRobotNotFound, id)
	}
	return b, nil
}

// Teams 按登记顺序返回全部参赛队。
func (r *Registry) Teams() []model.Team {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Team, 0, len(r.teams))
	for _, id := range r.teamOrder {
		out = append(out, r.teams[id])
	}
	return out
}

// Robots 按登记顺序返回全部机器人。
func (r *Registry) Robots() []model.Robot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.Robot, 0, len(r.robots))
	for _, id := range r.robotOrder {
		out = append(out, r.robots[id])
	}
	return out
}

// RobotsOfTeam 返回某参赛队的机器人编号。
func (r *Registry) RobotsOfTeam(teamID string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, 4)
	for id, b := range r.robots {
		if b.TeamID == teamID {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// CountByClass 按机器人级别统计数量。
func (r *Registry) CountByClass() map[model.RobotClass]int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[model.RobotClass]int)
	for _, c := range model.AllRobotClasses() {
		out[c] = 0
	}
	for _, b := range r.robots {
		out[b.Class]++
	}
	return out
}

// Describe 返回机器人的单行描述。
func Describe(b model.Robot) string {
	return fmt.Sprintf("%s %s（%s）%s 身高%.2fm 质量%.1fkg 自由度%d",
		b.ID, b.Name, b.TeamID, b.Class.DisplayName(), b.HeightM, b.MassKG, b.DOF)
}

// DescribeTeam 返回参赛队的单行描述。
func DescribeTeam(t model.Team) string {
	status := "参赛中"
	if !t.Active {
		status = "已退赛"
	}
	return fmt.Sprintf("%s %s %s %s", t.ID, t.Name, t.Region, status)
}
