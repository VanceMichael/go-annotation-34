// Package report 汇总赛程、成绩与参赛规模报表。
package report

import (
	"fmt"
	"sort"

	"roboarena/internal/model"
	"roboarena/internal/roster"
	"roboarena/internal/scene"
	"roboarena/internal/score"
)

// EventRow 是赛程报表中的一行。
type EventRow struct {
	EventID    string `json:"event_id"`
	Name       string `json:"name"`
	Discipline string `json:"discipline"`
	Class      string `json:"class"`
	// Scored 报告该赛项是否按维度评分细则计分。
	Scored bool `json:"scored"`
	// Criteria 是评分维度数量，未配置细则时为 0。
	Criteria int `json:"criteria"`
	Attempts int `json:"attempts"`
}

// Schedule 生成赛程报表。
func Schedule(reg *scene.Registry) []EventRow {
	events := reg.List()
	out := make([]EventRow, 0, len(events))
	for _, e := range events {
		criteria := 0
		if e.Rubric != nil {
			criteria = len(e.Rubric.Weights)
		}
		out = append(out, EventRow{
			EventID:    e.ID,
			Name:       e.Name,
			Discipline: string(e.Discipline),
			Class:      string(e.Class),
			Scored:     e.Scored(),
			Criteria:   criteria,
			Attempts:   e.Attempts,
		})
	}
	return out
}

// MedalRow 是奖牌榜中的一行。
type MedalRow struct {
	TeamID string `json:"team_id"`
	Name   string `json:"name"`
	Region string `json:"region"`
	Gold   int    `json:"gold"`
	Silver int    `json:"silver"`
	Bronze int    `json:"bronze"`
	// Points 是积分，金银铜分别记 3、2、1 分。
	Points int `json:"points"`
}

// Medals 依据各赛项排名生成奖牌榜。
func Medals(r *roster.Registry, standings []score.Standing) []MedalRow {
	agg := make(map[string]*MedalRow)
	for _, t := range r.Teams() {
		agg[t.ID] = &MedalRow{TeamID: t.ID, Name: t.Name, Region: t.Region}
	}
	for _, s := range standings {
		row, ok := agg[s.TeamID]
		if !ok {
			continue
		}
		switch s.Rank {
		case 1:
			row.Gold++
			row.Points += 3
		case 2:
			row.Silver++
			row.Points += 2
		case 3:
			row.Bronze++
			row.Points++
		}
	}
	out := make([]MedalRow, 0, len(agg))
	for _, v := range agg {
		out = append(out, *v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Points != out[j].Points {
			return out[i].Points > out[j].Points
		}
		return out[i].TeamID < out[j].TeamID
	})
	return out
}

// ScaleSummary 是参赛规模汇总。
type ScaleSummary struct {
	Teams       int            `json:"teams"`
	ActiveTeams int            `json:"active_teams"`
	Robots      int            `json:"robots"`
	ByClass     map[string]int `json:"by_class"`
	Events      int            `json:"events"`
	// ScoredEvents 是按维度细则计分的赛项数。
	ScoredEvents int `json:"scored_events"`
}

// Scale 生成参赛规模报表。
func Scale(r *roster.Registry, reg *scene.Registry) ScaleSummary {
	byClass := make(map[string]int)
	counts := r.CountByClass()
	for _, c := range model.AllRobotClasses() {
		byClass[string(c)] = counts[c]
	}
	active := 0
	for _, t := range r.Teams() {
		if t.Active {
			active++
		}
	}
	return ScaleSummary{
		Teams:        len(r.Teams()),
		ActiveTeams:  active,
		Robots:       len(r.Robots()),
		ByClass:      byClass,
		Events:       len(reg.List()),
		ScoredEvents: len(reg.ScoredEvents()),
	}
}

// Describe 返回参赛规模汇总的单行描述。
func Describe(s ScaleSummary) string {
	return fmt.Sprintf("参赛队%d（在赛%d） 机器人%d 赛项%d（计分%d）",
		s.Teams, s.ActiveTeams, s.Robots, s.Events, s.ScoredEvents)
}
