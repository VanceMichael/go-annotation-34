package roster_test

import (
	"errors"
	"testing"

	"roboarena/internal/model"
	"roboarena/internal/roster"
	"roboarena/internal/seed"
)

func newRegistry(t *testing.T) *roster.Registry {
	t.Helper()
	r := roster.NewRegistry()
	if err := r.AddTeams(seed.Teams()); err != nil {
		t.Fatalf("装载参赛队失败: %v", err)
	}
	if err := r.AddRobots(seed.Robots()); err != nil {
		t.Fatalf("装载机器人失败: %v", err)
	}
	return r
}

func TestTeamsAndRobotsLoaded(t *testing.T) {
	r := newRegistry(t)
	if len(r.Teams()) != len(seed.Teams()) {
		t.Fatalf("参赛队数应为 %d, 实际 %d", len(seed.Teams()), len(r.Teams()))
	}
	if len(r.Robots()) != len(seed.Robots()) {
		t.Fatalf("机器人数应为 %d, 实际 %d", len(seed.Robots()), len(r.Robots()))
	}
}

func TestRobotRequiresKnownTeam(t *testing.T) {
	r := roster.NewRegistry()
	if err := r.AddTeams(seed.Teams()); err != nil {
		t.Fatalf("装载参赛队失败: %v", err)
	}
	err := r.AddRobot(model.Robot{ID: "R-X", TeamID: "T-NOPE", Name: "野",
		Class: model.ClassFull, HeightM: 1.6, MassKG: 50, DOF: 30})
	if !errors.Is(err, model.ErrTeamNotFound) {
		t.Fatalf("未登记参赛队应返回 ErrTeamNotFound, 得到 %v", err)
	}
}

func TestRobotClassMustMatchHeight(t *testing.T) {
	r := newRegistry(t)
	err := r.AddRobot(model.Robot{ID: "R-X", TeamID: "T-01", Name: "错级",
		Class: model.ClassMicro, HeightM: 1.6, MassKG: 50, DOF: 30})
	if !errors.Is(err, model.ErrInvalidRobot) {
		t.Fatalf("级别与身高不符应返回 ErrInvalidRobot, 得到 %v", err)
	}
}

func TestLookupNotFound(t *testing.T) {
	r := newRegistry(t)
	if _, err := r.Team("T-NOPE"); !errors.Is(err, model.ErrTeamNotFound) {
		t.Fatalf("应返回 ErrTeamNotFound, 得到 %v", err)
	}
	if _, err := r.Robot("R-NOPE"); !errors.Is(err, model.ErrRobotNotFound) {
		t.Fatalf("应返回 ErrRobotNotFound, 得到 %v", err)
	}
}

func TestRobotsOfTeamIsSorted(t *testing.T) {
	r := newRegistry(t)
	got := r.RobotsOfTeam("T-01")
	if len(got) != 2 {
		t.Fatalf("T-01 应有 2 台机器人, 实际 %d", len(got))
	}
	if got[0] > got[1] {
		t.Fatalf("结果应按编号升序: %v", got)
	}
}

func TestCountByClassCoversAllClasses(t *testing.T) {
	r := newRegistry(t)
	counts := r.CountByClass()
	total := 0
	for _, c := range model.AllRobotClasses() {
		if _, ok := counts[c]; !ok {
			t.Fatalf("统计应覆盖级别 %s", c)
		}
		total += counts[c]
	}
	if total != len(seed.Robots()) {
		t.Fatalf("分级别合计 %d 与总数 %d 不一致", total, len(seed.Robots()))
	}
}

func TestDescribeNotEmpty(t *testing.T) {
	r := newRegistry(t)
	b, err := r.Robot("R-01")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if roster.Describe(b) == "" {
		t.Fatal("机器人描述不应为空")
	}
	tm, err := r.Team("T-05")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if roster.DescribeTeam(tm) == "" {
		t.Fatal("参赛队描述不应为空")
	}
}
