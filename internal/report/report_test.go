package report_test

import (
	"testing"

	"roboarena/internal/report"
	"roboarena/internal/roster"
	"roboarena/internal/scene"
	"roboarena/internal/score"
	"roboarena/internal/seed"
)

func build(t *testing.T) (*roster.Registry, *scene.Registry) {
	t.Helper()
	r := roster.NewRegistry()
	if err := r.AddTeams(seed.Teams()); err != nil {
		t.Fatalf("装载参赛队失败: %v", err)
	}
	if err := r.AddRobots(seed.Robots()); err != nil {
		t.Fatalf("装载机器人失败: %v", err)
	}
	reg := scene.NewRegistry()
	if err := reg.AddAll(seed.Events()); err != nil {
		t.Fatalf("装载赛项失败: %v", err)
	}
	return r, reg
}

func TestScheduleMarksUnscoredEvents(t *testing.T) {
	_, reg := build(t)
	rows := report.Schedule(reg)
	if len(rows) != len(seed.Events()) {
		t.Fatalf("赛程应覆盖全部赛项: %d / %d", len(rows), len(seed.Events()))
	}
	unscored := 0
	for _, r := range rows {
		if !r.Scored {
			unscored++
			if r.Criteria != 0 {
				t.Fatalf("未配置细则的赛项 %s 维度数应为 0, 实际 %d", r.EventID, r.Criteria)
			}
		}
	}
	if unscored != len(seed.UnscoredEventIDs()) {
		t.Fatalf("未计分赛项应为 %d 个, 实际 %d", len(seed.UnscoredEventIDs()), unscored)
	}
}

func TestScaleSummary(t *testing.T) {
	r, reg := build(t)
	s := report.Scale(r, reg)
	if s.Teams != len(seed.Teams()) || s.Robots != len(seed.Robots()) {
		t.Fatalf("规模统计不符: %+v", s)
	}
	if s.Events != len(seed.Events()) {
		t.Fatalf("赛项数不符: %d", s.Events)
	}
	if s.ScoredEvents != len(seed.Events())-len(seed.UnscoredEventIDs()) {
		t.Fatalf("计分赛项数不符: %d", s.ScoredEvents)
	}
	if s.ActiveTeams >= s.Teams {
		t.Fatalf("样例数据中应存在已退赛的参赛队: %+v", s)
	}
	if report.Describe(s) == "" {
		t.Fatal("描述不应为空")
	}
}

func TestMedalsRankedByPoints(t *testing.T) {
	r, reg := build(t)
	tallies, _, err := score.ComputeAll(reg.List(), seed.Runs())
	if err != nil {
		t.Fatalf("全场计分失败: %v", err)
	}
	all := make([]score.Standing, 0, 16)
	for _, tl := range tallies {
		all = append(all, score.Rank(tl, seed.RobotTeam())...)
	}
	rows := report.Medals(r, all)
	if len(rows) != len(seed.Teams()) {
		t.Fatalf("奖牌榜应覆盖全部参赛队: %d / %d", len(rows), len(seed.Teams()))
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Points < rows[i].Points {
			t.Fatalf("奖牌榜应按积分降序: %d < %d", rows[i-1].Points, rows[i].Points)
		}
	}
	totalGold := 0
	for _, row := range rows {
		totalGold += row.Gold
	}
	if totalGold == 0 {
		t.Fatal("应至少产生一枚金牌")
	}
}

func TestMedalsPointsMatchMedals(t *testing.T) {
	r, reg := build(t)
	tallies, _, err := score.ComputeAll(reg.List(), seed.Runs())
	if err != nil {
		t.Fatalf("全场计分失败: %v", err)
	}
	all := make([]score.Standing, 0, 16)
	for _, tl := range tallies {
		all = append(all, score.Rank(tl, seed.RobotTeam())...)
	}
	for _, row := range report.Medals(r, all) {
		want := row.Gold*3 + row.Silver*2 + row.Bronze
		if row.Points != want {
			t.Fatalf("参赛队 %s 积分应为 %d, 实际 %d", row.TeamID, want, row.Points)
		}
	}
}
