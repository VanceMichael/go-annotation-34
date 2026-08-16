package model_test

import (
	"errors"
	"testing"

	"roboarena/internal/model"
)

func TestParseDisciplineRoundTrip(t *testing.T) {
	for _, d := range model.AllDisciplines() {
		got, err := model.ParseDiscipline(string(d))
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", d, err)
		}
		if got != d || got.DisplayName() == "" {
			t.Fatalf("解析或中文名异常: %s -> %s", d, got)
		}
	}
	if _, err := model.ParseDiscipline("swim"); !errors.Is(err, model.ErrUnknownDiscipline) {
		t.Fatalf("未知赛项类型应返回 ErrUnknownDiscipline, 得到 %v", err)
	}
}

func TestParseRobotClassRoundTrip(t *testing.T) {
	for _, c := range model.AllRobotClasses() {
		got, err := model.ParseRobotClass(string(c))
		if err != nil || got != c {
			t.Fatalf("解析 %s 异常: %s %v", c, got, err)
		}
	}
	if _, err := model.ParseRobotClass("giant"); !errors.Is(err, model.ErrUnknownRobotClass) {
		t.Fatalf("未知级别应返回 ErrUnknownRobotClass, 得到 %v", err)
	}
}

func TestClassForHeightBoundaries(t *testing.T) {
	cases := []struct {
		h    float64
		want model.RobotClass
	}{
		{0.79, model.ClassMicro},
		{0.80, model.ClassHalf},
		{1.29, model.ClassHalf},
		{1.30, model.ClassFull},
		{1.75, model.ClassFull},
	}
	for _, c := range cases {
		if got := model.ClassForHeight(c.h); got != c.want {
			t.Fatalf("身高 %.2f 应判为 %s, 实际 %s", c.h, c.want, got)
		}
	}
}

func TestParseCriterionRoundTrip(t *testing.T) {
	for _, c := range model.AllCriteria() {
		got, err := model.ParseCriterion(string(c))
		if err != nil || got != c || got.DisplayName() == "" {
			t.Fatalf("解析维度 %s 异常: %s %v", c, got, err)
		}
	}
	if _, err := model.ParseCriterion("style"); !errors.Is(err, model.ErrUnknownCriterion) {
		t.Fatalf("未知维度应返回 ErrUnknownCriterion, 得到 %v", err)
	}
}

func TestTeamValidate(t *testing.T) {
	ok := model.Team{ID: "T-1", Name: "队", Region: "北京"}
	if err := ok.Validate(); err != nil {
		t.Fatalf("合法参赛队应通过: %v", err)
	}
	bad := ok
	bad.Region = ""
	if err := bad.Validate(); !errors.Is(err, model.ErrInvalidTeam) {
		t.Fatalf("缺少赛区应返回 ErrInvalidTeam, 得到 %v", err)
	}
}

func TestRobotValidate(t *testing.T) {
	ok := model.Robot{ID: "R-1", TeamID: "T-1", Name: "机", Class: model.ClassFull,
		HeightM: 1.6, MassKG: 50, DOF: 30}
	if err := ok.Validate(); err != nil {
		t.Fatalf("合法机器人应通过: %v", err)
	}
	for _, mut := range []func(*model.Robot){
		func(r *model.Robot) { r.HeightM = 0 },
		func(r *model.Robot) { r.MassKG = 0 },
		func(r *model.Robot) { r.DOF = 0 },
		func(r *model.Robot) { r.TeamID = "" },
	} {
		bad := ok
		mut(&bad)
		if err := bad.Validate(); !errors.Is(err, model.ErrInvalidRobot) {
			t.Fatalf("非法机器人应返回 ErrInvalidRobot, 得到 %v", err)
		}
	}
}

func TestMarksValidate(t *testing.T) {
	if err := (model.Marks{}).Validate(); !errors.Is(err, model.ErrInvalidRun) {
		t.Fatalf("空得分应返回 ErrInvalidRun, 得到 %v", err)
	}
	if err := (model.Marks{model.CriterionCompletion: 101}).Validate(); !errors.Is(err, model.ErrInvalidRun) {
		t.Fatalf("越界得分应返回 ErrInvalidRun, 得到 %v", err)
	}
	if err := (model.Marks{model.CriterionCompletion: 88}).Validate(); err != nil {
		t.Fatalf("合法得分应通过: %v", err)
	}
}

func TestRunValidate(t *testing.T) {
	ok := model.Run{ID: "RUN-1", EventID: "E-1", RobotID: "R-1", Attempt: 1,
		Marks: model.Marks{model.CriterionCompletion: 80}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("合法跑分应通过: %v", err)
	}
	for _, mut := range []func(*model.Run){
		func(r *model.Run) { r.Attempt = 0 },
		func(r *model.Run) { r.Penalty = -1 },
		func(r *model.Run) { r.DurationS = -1 },
		func(r *model.Run) { r.EventID = "" },
	} {
		bad := ok
		mut(&bad)
		if err := bad.Validate(); !errors.Is(err, model.ErrInvalidRun) {
			t.Fatalf("非法跑分应返回 ErrInvalidRun, 得到 %v", err)
		}
	}
}

func TestSortRunsIsStable(t *testing.T) {
	items := []model.Run{
		{ID: "b", EventID: "E-2", RobotID: "R-1", Attempt: 1},
		{ID: "a", EventID: "E-1", RobotID: "R-2", Attempt: 1},
		{ID: "c", EventID: "E-1", RobotID: "R-1", Attempt: 2},
		{ID: "d", EventID: "E-1", RobotID: "R-1", Attempt: 1},
	}
	model.SortRuns(items)
	want := []string{"d", "c", "a", "b"}
	for i, id := range want {
		if items[i].ID != id {
			t.Fatalf("排序结果不符, 第 %d 项应为 %s, 实际 %s", i, id, items[i].ID)
		}
	}
}
