package scene_test

import (
	"errors"
	"testing"

	"roboarena/internal/model"
	"roboarena/internal/scene"
	"roboarena/internal/seed"
)

func eventByID(t *testing.T, id string) scene.Event {
	t.Helper()
	for _, e := range seed.Events() {
		if e.ID == id {
			return e
		}
	}
	t.Fatalf("样例数据缺少赛项 %s", id)
	return scene.Event{}
}

func runFor(t *testing.T, eventID string) model.Run {
	t.Helper()
	for _, r := range seed.Runs() {
		if r.EventID == eventID {
			return r
		}
	}
	t.Fatalf("样例数据缺少赛项 %s 的跑分", eventID)
	return model.Run{}
}

func TestScoreWithoutRubricReturnsSentinel(t *testing.T) {
	for _, id := range seed.UnscoredEventIDs() {
		ev := eventByID(t, id)
		if ev.Rubric != nil {
			t.Fatalf("赛项 %s 在样例数据中应当没有评分细则", id)
		}
		_, err := scene.Score(ev, runFor(t, id))
		if !errors.Is(err, model.ErrRubricMissing) {
			t.Fatalf("赛项 %s 未配置细则时应返回 ErrRubricMissing, 得到 %v", id, err)
		}
	}
}

func TestScoreWithoutRubricAcrossRuns(t *testing.T) {
	ev := eventByID(t, "E-SPRINT")
	for _, r := range seed.Runs() {
		_, err := scene.Score(ev, r)
		if !errors.Is(err, model.ErrRubricMissing) {
			t.Fatalf("跑分 %s 在未配置细则的赛项上应返回 ErrRubricMissing, 得到 %v", r.ID, err)
		}
	}
}

func TestScoreWithoutRubricDoesNotDependOnRunOrder(t *testing.T) {
	ev := eventByID(t, "E-FREE")
	// 先用一条非法跑分：跑分校验应当先于评分细则缺失被报出。
	bad := model.Run{ID: "", EventID: ev.ID, RobotID: "R-01", Attempt: 1}
	if _, err := scene.Score(ev, bad); !errors.Is(err, model.ErrInvalidRun) {
		t.Fatalf("非法跑分应返回 ErrInvalidRun, 得到 %v", err)
	}
	// 合法跑分才走到细则缺失这一步。
	if _, err := scene.Score(ev, runFor(t, ev.ID)); !errors.Is(err, model.ErrRubricMissing) {
		t.Fatalf("应返回 ErrRubricMissing, 得到 %v", err)
	}
}

func TestScoreAppliesWeights(t *testing.T) {
	ev := eventByID(t, "E-MANIP")
	run := model.Run{
		ID: "RUN-T", EventID: ev.ID, RobotID: "R-01", TeamID: "T-01", Attempt: 1,
		Marks: model.Marks{
			model.CriterionCompletion: 100,
			model.CriterionStability:  100,
			model.CriterionAutonomy:   100,
		},
	}
	res, err := scene.Score(ev, run)
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	if res.Raw != 100 {
		t.Fatalf("满分时原始分应为 100, 实际 %.2f", res.Raw)
	}
	if res.Final != 100 {
		t.Fatalf("无扣分时最终得分应为 100, 实际 %.2f", res.Final)
	}
}

func TestScoreCapsPenalty(t *testing.T) {
	ev := eventByID(t, "E-MANIP") // 扣分上限 20
	run := model.Run{
		ID: "RUN-T", EventID: ev.ID, RobotID: "R-01", TeamID: "T-01", Attempt: 1,
		Marks: model.Marks{
			model.CriterionCompletion: 100,
			model.CriterionStability:  100,
			model.CriterionAutonomy:   100,
		},
		Penalty: 50,
	}
	res, err := scene.Score(ev, run)
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	if res.Penalty != 20 {
		t.Fatalf("扣分应受上限约束为 20, 实际 %.2f", res.Penalty)
	}
	if res.Final != 80 {
		t.Fatalf("最终得分应为 80, 实际 %.2f", res.Final)
	}
}

func TestScoreNeverNegative(t *testing.T) {
	ev := eventByID(t, "E-SCENE-A")
	run := model.Run{
		ID: "RUN-T", EventID: ev.ID, RobotID: "R-01", TeamID: "T-01", Attempt: 1,
		Marks:   model.Marks{model.CriterionCompletion: 1},
		Penalty: 100,
	}
	res, err := scene.Score(ev, run)
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	if res.Final < 0 {
		t.Fatalf("最终得分不应为负, 实际 %.2f", res.Final)
	}
}

func TestScoreMarksRetiredRunAsNotCounted(t *testing.T) {
	ev := eventByID(t, "E-SCENE-A")
	run := runFor(t, ev.ID)
	run.Retired = true
	res, err := scene.Score(ev, run)
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	if res.Counted {
		t.Fatal("退赛的跑分不应计入成绩")
	}
}

func TestScoreBreakdownSumsToRaw(t *testing.T) {
	ev := eventByID(t, "E-SCENE-A")
	res, err := scene.Score(ev, runFor(t, ev.ID))
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	sum := 0.0
	for _, v := range res.Breakdown {
		sum += v
	}
	if diff := sum - res.Raw; diff > 0.05 || diff < -0.05 {
		t.Fatalf("各维度贡献合计 %.2f 与原始分 %.2f 不一致", sum, res.Raw)
	}
}

func TestRubricValidateRejectsBadWeights(t *testing.T) {
	r := &scene.Rubric{Weights: map[model.Criterion]int{model.CriterionCompletion: 60}}
	if err := r.Validate(); !errors.Is(err, model.ErrRubricInvalid) {
		t.Fatalf("权重合计不足应返回 ErrRubricInvalid, 得到 %v", err)
	}
	r = &scene.Rubric{Weights: map[model.Criterion]int{model.CriterionCompletion: 100}, PenaltyCap: -1}
	if err := r.Validate(); !errors.Is(err, model.ErrRubricInvalid) {
		t.Fatalf("扣分上限为负应返回 ErrRubricInvalid, 得到 %v", err)
	}
}

func TestRegistryScoredEvents(t *testing.T) {
	reg := scene.NewRegistry()
	if err := reg.AddAll(seed.Events()); err != nil {
		t.Fatalf("装载赛项失败: %v", err)
	}
	scored := reg.ScoredEvents()
	if len(scored) != len(seed.Events())-len(seed.UnscoredEventIDs()) {
		t.Fatalf("计分赛项数应为 %d, 实际 %d",
			len(seed.Events())-len(seed.UnscoredEventIDs()), len(scored))
	}
	for _, id := range seed.UnscoredEventIDs() {
		for _, s := range scored {
			if s == id {
				t.Fatalf("赛项 %s 不应出现在计分赛项中", id)
			}
		}
	}
}

func TestRegistryGetNotFound(t *testing.T) {
	reg := scene.NewRegistry()
	if _, err := reg.Get("E-NOPE"); !errors.Is(err, model.ErrEventNotFound) {
		t.Fatalf("不存在的赛项应返回 ErrEventNotFound, 得到 %v", err)
	}
}

func TestCheckClass(t *testing.T) {
	ev := eventByID(t, "E-SCENE-B") // 半尺寸
	half := model.Robot{ID: "R-03", Class: model.ClassHalf}
	if err := scene.CheckClass(ev, half); err != nil {
		t.Fatalf("级别一致应通过: %v", err)
	}
	full := model.Robot{ID: "R-01", Class: model.ClassFull}
	if err := scene.CheckClass(ev, full); !errors.Is(err, model.ErrClassMismatch) {
		t.Fatalf("级别不一致应返回 ErrClassMismatch, 得到 %v", err)
	}
}
