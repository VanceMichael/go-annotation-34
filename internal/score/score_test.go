package score_test

import (
	"testing"

	"roboarena/internal/scene"
	"roboarena/internal/score"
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

func TestComputeSkipsEventWithoutRubric(t *testing.T) {
	for _, id := range seed.UnscoredEventIDs() {
		ev := eventByID(t, id)
		tally, err := score.Compute(ev, seed.Runs())
		if err != nil {
			t.Fatalf("未配置细则的赛项 %s 应被跳过而不是报错: %v", id, err)
		}
		if len(tally.Skipped) != 1 {
			t.Fatalf("赛项 %s 应记入 1 条跳过原因, 实际 %d", id, len(tally.Skipped))
		}
		if len(tally.Results) != 0 {
			t.Fatalf("赛项 %s 不应产生计分结果, 实际 %d 条", id, len(tally.Results))
		}
	}
}

func TestComputeAllScoresRemainingEvents(t *testing.T) {
	tallies, skipped, err := score.ComputeAll(seed.Events(), seed.Runs())
	if err != nil {
		t.Fatalf("全场计分不应中断: %v", err)
	}
	if len(skipped) != len(seed.UnscoredEventIDs()) {
		t.Fatalf("应跳过 %d 个赛项, 实际 %d",
			len(seed.UnscoredEventIDs()), len(skipped))
	}
	want := len(seed.Events()) - len(seed.UnscoredEventIDs())
	if len(tallies) != want {
		t.Fatalf("应产出 %d 个赛项的成绩, 实际 %d", want, len(tallies))
	}
	total := 0
	for _, tl := range tallies {
		if len(tl.Results) == 0 {
			t.Fatalf("赛项 %s 应有计分结果", tl.EventID)
		}
		total += len(tl.Results)
	}
	if total == 0 {
		t.Fatal("全场应至少产出一条计分结果")
	}
}

func TestComputeAllUnaffectedByEventOrder(t *testing.T) {
	events := seed.Events()
	// 把未配置细则的赛项放到最前面，计分仍应覆盖其余赛项。
	reordered := make([]scene.Event, 0, len(events))
	for _, e := range events {
		if !e.Scored() {
			reordered = append(reordered, e)
		}
	}
	for _, e := range events {
		if e.Scored() {
			reordered = append(reordered, e)
		}
	}
	tallies, skipped, err := score.ComputeAll(reordered, seed.Runs())
	if err != nil {
		t.Fatalf("全场计分不应中断: %v", err)
	}
	if len(skipped) != len(seed.UnscoredEventIDs()) {
		t.Fatalf("应跳过 %d 个赛项, 实际 %d", len(seed.UnscoredEventIDs()), len(skipped))
	}
	if len(tallies) != len(events)-len(seed.UnscoredEventIDs()) {
		t.Fatalf("成绩赛项数不符: %d", len(tallies))
	}
}

func TestRankSortsByBestScore(t *testing.T) {
	ev := eventByID(t, "E-SCENE-A")
	tally, err := score.Compute(ev, seed.Runs())
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	standings := score.Rank(tally, seed.RobotTeam())
	if len(standings) < 2 {
		t.Fatalf("排行榜至少应有 2 行, 实际 %d", len(standings))
	}
	for i := 1; i < len(standings); i++ {
		if standings[i-1].Best < standings[i].Best {
			t.Fatalf("排名应按成绩降序: 第%d名 %.2f < 第%d名 %.2f",
				standings[i-1].Rank, standings[i-1].Best,
				standings[i].Rank, standings[i].Best)
		}
	}
	if standings[0].Rank != 1 {
		t.Fatalf("首行名次应为 1, 实际 %d", standings[0].Rank)
	}
}

func TestRankIsStableAcrossRuns(t *testing.T) {
	ev := eventByID(t, "E-SCENE-B")
	tally, err := score.Compute(ev, seed.Runs())
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	first := score.Rank(tally, seed.RobotTeam())
	second := score.Rank(tally, seed.RobotTeam())
	if len(first) != len(second) {
		t.Fatalf("两次排名行数不一致: %d / %d", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("第 %d 行排名不稳定: %+v / %+v", i, first[i], second[i])
		}
	}
}

func TestVerifyAcceptsConsistentStandings(t *testing.T) {
	for _, ev := range seed.Events() {
		if !ev.Scored() {
			continue
		}
		tally, err := score.Compute(ev, seed.Runs())
		if err != nil {
			t.Fatalf("赛项 %s 计分失败: %v", ev.ID, err)
		}
		standings := score.Rank(tally, seed.RobotTeam())
		if err := score.Verify(tally, standings); err != nil {
			t.Fatalf("赛项 %s 排名与计分应一致: %v", ev.ID, err)
		}
	}
}

func TestRetiredRunsCountedSeparately(t *testing.T) {
	ev := eventByID(t, "E-SCENE-A")
	tally, err := score.Compute(ev, seed.Runs())
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	standings := score.Rank(tally, seed.RobotTeam())
	retired := 0
	for _, s := range standings {
		retired += s.Retired
	}
	if retired == 0 {
		t.Fatal("样例数据中应存在退赛的跑分")
	}
}

func TestComputeIgnoresRunsOfOtherEvents(t *testing.T) {
	ev := eventByID(t, "E-MANIP")
	tally, err := score.Compute(ev, seed.Runs())
	if err != nil {
		t.Fatalf("计分失败: %v", err)
	}
	for _, r := range tally.Results {
		if r.EventID != ev.ID {
			t.Fatalf("结果中出现其他赛项的跑分: %s", r.RunID)
		}
	}
}
