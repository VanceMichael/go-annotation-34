// Package score 汇总场景赛成绩并生成排名。
package score

import (
	"errors"
	"fmt"
	"sort"

	"roboarena/internal/model"
	"roboarena/internal/scene"
)

// Standing 是排行榜上的一行。
type Standing struct {
	Rank    int    `json:"rank"`
	TeamID  string `json:"team_id"`
	RobotID string `json:"robot_id"`
	EventID string `json:"event_id"`
	// Best 是该机器人在该赛项中的最好成绩。
	Best float64 `json:"best"`
	// Attempts 是计入成绩的尝试次数。
	Attempts int `json:"attempts"`
	// Retired 是中途退赛的尝试次数。
	Retired int `json:"retired"`
}

// Tally 汇总某赛项内全部跑分的计分结果。
type Tally struct {
	EventID string             `json:"event_id"`
	Results []scene.Result     `json:"results"`
	Skipped []SkippedEvent     `json:"skipped"`
	Best    map[string]float64 `json:"best"`
}

// SkippedEvent 记录被跳过的赛项及原因。
type SkippedEvent struct {
	EventID string `json:"event_id"`
	Reason  string `json:"reason"`
}

// Compute 计算一个赛项内全部跑分的成绩。
func Compute(ev scene.Event, runs []model.Run) (Tally, error) {
	t := Tally{EventID: ev.ID, Best: make(map[string]float64)}
	ordered := make([]model.Run, len(runs))
	copy(ordered, runs)
	model.SortRuns(ordered)

	for _, r := range ordered {
		if r.EventID != ev.ID {
			continue
		}
		res, err := scene.Score(ev, r)
		if err != nil {
			if errors.Is(err, model.ErrRubricMissing) {
				t.Skipped = append(t.Skipped, SkippedEvent{
					EventID: ev.ID,
					Reason:  err.Error(),
				})
				return t, nil
			}
			return t, err
		}
		t.Results = append(t.Results, res)
		if !res.Counted {
			continue
		}
		if cur, ok := t.Best[res.RobotID]; !ok || res.Final > cur {
			t.Best[res.RobotID] = res.Final
		}
	}
	return t, nil
}

// ComputeAll 计算全部赛项的成绩。
//
// 未配置评分细则的赛项被跳过并记入 skipped，不中断其余赛项的计分。
func ComputeAll(events []scene.Event, runs []model.Run) ([]Tally, []SkippedEvent, error) {
	tallies := make([]Tally, 0, len(events))
	skipped := make([]SkippedEvent, 0, 2)
	for _, ev := range events {
		t, err := Compute(ev, runs)
		if err != nil {
			return nil, nil, err
		}
		skipped = append(skipped, t.Skipped...)
		if len(t.Skipped) > 0 {
			continue
		}
		tallies = append(tallies, t)
	}
	return tallies, skipped, nil
}

// Rank 依据计分结果生成排名。
//
// 成绩由高到低排序；成绩相同时按机器人编号升序，保证排名稳定。
func Rank(t Tally, robotTeam map[string]string) []Standing {
	type row struct {
		robotID  string
		best     float64
		attempts int
		retired  int
	}
	agg := make(map[string]*row)
	for _, res := range t.Results {
		r, ok := agg[res.RobotID]
		if !ok {
			r = &row{robotID: res.RobotID}
			agg[res.RobotID] = r
		}
		if res.Counted {
			r.attempts++
			if res.Final > r.best {
				r.best = res.Final
			}
		} else {
			r.retired++
		}
	}

	rows := make([]*row, 0, len(agg))
	for _, r := range agg {
		rows = append(rows, r)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].best != rows[j].best {
			return rows[i].best > rows[j].best
		}
		return rows[i].robotID < rows[j].robotID
	})

	out := make([]Standing, 0, len(rows))
	for i, r := range rows {
		out = append(out, Standing{
			Rank:     i + 1,
			TeamID:   robotTeam[r.robotID],
			RobotID:  r.robotID,
			EventID:  t.EventID,
			Best:     r.best,
			Attempts: r.attempts,
			Retired:  r.retired,
		})
	}
	return out
}

// Verify 交叉核对计分结果与排名。
func Verify(t Tally, standings []Standing) error {
	best := make(map[string]float64)
	for _, s := range standings {
		best[s.RobotID] = s.Best
	}
	for robotID, want := range t.Best {
		got, ok := best[robotID]
		if !ok {
			return fmt.Errorf("%w: 机器人 %s 缺少排名", model.ErrScoreMismatch, robotID)
		}
		if got != want {
			return fmt.Errorf("%w: 机器人 %s 最好成绩 %.2f, 排名记录 %.2f",
				model.ErrScoreMismatch, robotID, want, got)
		}
	}
	for i := 1; i < len(standings); i++ {
		if standings[i-1].Best < standings[i].Best {
			return fmt.Errorf("%w: 第 %d 名成绩 %.2f 低于第 %d 名 %.2f",
				model.ErrRankUnstable, standings[i-1].Rank, standings[i-1].Best,
				standings[i].Rank, standings[i].Best)
		}
	}
	return nil
}

// Describe 返回排行榜行的单行描述。
func Describe(s Standing) string {
	return fmt.Sprintf("第%d名 %s %s 赛项%s 最好成绩%.2f 有效%d次 退赛%d次",
		s.Rank, s.TeamID, s.RobotID, s.EventID, s.Best, s.Attempts, s.Retired)
}
