// Package seed 提供内置样例数据，仅用于本地演练。
package seed

import (
	"fmt"
	"time"

	"roboarena/internal/model"
	"roboarena/internal/scene"
)

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 8, day, hour, minute, 0, 0, time.UTC)
}

// Now 返回样例数据使用的固定当前时间。
func Now() time.Time {
	return at(16, 9, 0)
}

// Teams 返回样例参赛队。
func Teams() []model.Team {
	return []model.Team{
		{ID: "T-01", Name: "京华具身智能", Region: "北京", Contact: "赛务组", Active: true},
		{ID: "T-02", Name: "钱塘机器人", Region: "杭州", Contact: "赛务组", Active: true},
		{ID: "T-03", Name: "珠江仿生实验室", Region: "广州", Contact: "赛务组", Active: true},
		{ID: "T-04", Name: "巴渝智造", Region: "重庆", Contact: "赛务组", Active: true},
		{ID: "T-05", Name: "松江原型队", Region: "上海", Contact: "赛务组", Active: false},
	}
}

// Robots 返回样例机器人。
func Robots() []model.Robot {
	return []model.Robot{
		{ID: "R-01", TeamID: "T-01", Name: "京华一号", Class: model.ClassFull, HeightM: 1.68, MassKG: 58, DOF: 32},
		{ID: "R-02", TeamID: "T-02", Name: "潮汐", Class: model.ClassFull, HeightM: 1.42, MassKG: 47, DOF: 28},
		{ID: "R-03", TeamID: "T-03", Name: "木棉", Class: model.ClassHalf, HeightM: 1.05, MassKG: 22, DOF: 24},
		{ID: "R-04", TeamID: "T-04", Name: "山城小匠", Class: model.ClassHalf, HeightM: 0.92, MassKG: 18, DOF: 22},
		{ID: "R-05", TeamID: "T-01", Name: "京华二号", Class: model.ClassMicro, HeightM: 0.62, MassKG: 7, DOF: 18},
		{ID: "R-06", TeamID: "T-02", Name: "钱塘微行", Class: model.ClassMicro, HeightM: 0.71, MassKG: 8, DOF: 18},
	}
}

func fullRubric() *scene.Rubric {
	return &scene.Rubric{
		Weights: map[model.Criterion]int{
			model.CriterionCompletion: 40,
			model.CriterionEfficiency: 20,
			model.CriterionStability:  20,
			model.CriterionSafety:     10,
			model.CriterionAutonomy:   10,
		},
		PenaltyCap: 15,
	}
}

func sortingRubric() *scene.Rubric {
	return &scene.Rubric{
		Weights: map[model.Criterion]int{
			model.CriterionCompletion: 50,
			model.CriterionEfficiency: 25,
			model.CriterionStability:  15,
			model.CriterionSafety:     10,
		},
		PenaltyCap: 10,
	}
}

func manipRubric() *scene.Rubric {
	return &scene.Rubric{
		Weights: map[model.Criterion]int{
			model.CriterionCompletion: 45,
			model.CriterionStability:  30,
			model.CriterionAutonomy:   25,
		},
		PenaltyCap: 20,
	}
}

// Events 返回样例赛项。
//
// E-SPRINT 与 E-FREE 是竞速与自由展示赛项，不按维度评分细则计分，
// 用于演练「赛项未配置评分细则」这一路径。
func Events() []scene.Event {
	return []scene.Event{
		{ID: "E-SCENE-A", Name: "场景赛·家政整理", Discipline: model.DisciplineScene,
			Class: model.ClassFull, Rubric: fullRubric(), Attempts: 2},
		{ID: "E-SCENE-B", Name: "场景赛·工业分拣", Discipline: model.DisciplineScene,
			Class: model.ClassHalf, Rubric: sortingRubric(), Attempts: 2},
		{ID: "E-MANIP", Name: "精细操作·装配", Discipline: model.DisciplineManipulation,
			Class: model.ClassFull, Rubric: manipRubric(), Attempts: 2},
		{ID: "E-SPRINT", Name: "竞速·百米", Discipline: model.DisciplineSprint,
			Class: model.ClassFull, Rubric: nil, Attempts: 3},
		{ID: "E-FREE", Name: "自由展示", Discipline: model.DisciplineFreestyle,
			Class: model.ClassMicro, Rubric: nil, Attempts: 1},
	}
}

// UnscoredEventIDs 返回未配置评分细则的赛项编号。
func UnscoredEventIDs() []string {
	return []string{"E-SPRINT", "E-FREE"}
}

func marks(completion, efficiency, stability, safety, autonomy float64) model.Marks {
	return model.Marks{
		model.CriterionCompletion: completion,
		model.CriterionEfficiency: efficiency,
		model.CriterionStability:  stability,
		model.CriterionSafety:     safety,
		model.CriterionAutonomy:   autonomy,
	}
}

func sortingMarks(completion, efficiency, stability, safety float64) model.Marks {
	return model.Marks{
		model.CriterionCompletion: completion,
		model.CriterionEfficiency: efficiency,
		model.CriterionStability:  stability,
		model.CriterionSafety:     safety,
	}
}

func manipMarks(completion, stability, autonomy float64) model.Marks {
	return model.Marks{
		model.CriterionCompletion: completion,
		model.CriterionStability:  stability,
		model.CriterionAutonomy:   autonomy,
	}
}

// Runs 返回样例跑分记录。
func Runs() []model.Run {
	return []model.Run{
		{ID: "RUN-001", EventID: "E-SCENE-A", RobotID: "R-01", TeamID: "T-01", Attempt: 1,
			Marks: marks(88, 76, 82, 95, 70), Penalty: 4, StartAt: at(16, 10, 0), DurationS: 214},
		{ID: "RUN-002", EventID: "E-SCENE-A", RobotID: "R-01", TeamID: "T-01", Attempt: 2,
			Marks: marks(92, 80, 85, 95, 74), Penalty: 2, StartAt: at(16, 11, 0), DurationS: 202},
		{ID: "RUN-003", EventID: "E-SCENE-A", RobotID: "R-02", TeamID: "T-02", Attempt: 1,
			Marks: marks(81, 84, 78, 90, 66), Penalty: 6, StartAt: at(16, 10, 30), DurationS: 198},
		{ID: "RUN-004", EventID: "E-SCENE-A", RobotID: "R-02", TeamID: "T-02", Attempt: 2,
			Marks: marks(0, 0, 0, 60, 0), Penalty: 0, Retired: true, StartAt: at(16, 11, 30), DurationS: 41},

		{ID: "RUN-011", EventID: "E-SCENE-B", RobotID: "R-03", TeamID: "T-03", Attempt: 1,
			Marks: sortingMarks(90, 72, 80, 92), Penalty: 3, StartAt: at(16, 13, 0), DurationS: 176},
		{ID: "RUN-012", EventID: "E-SCENE-B", RobotID: "R-03", TeamID: "T-03", Attempt: 2,
			Marks: sortingMarks(86, 78, 76, 92), Penalty: 12, StartAt: at(16, 13, 40), DurationS: 168},
		{ID: "RUN-013", EventID: "E-SCENE-B", RobotID: "R-04", TeamID: "T-04", Attempt: 1,
			Marks: sortingMarks(74, 88, 70, 88), Penalty: 0, StartAt: at(16, 14, 0), DurationS: 159},

		{ID: "RUN-021", EventID: "E-MANIP", RobotID: "R-01", TeamID: "T-01", Attempt: 1,
			Marks: manipMarks(79, 84, 68), Penalty: 5, StartAt: at(16, 15, 0), DurationS: 240},
		{ID: "RUN-022", EventID: "E-MANIP", RobotID: "R-02", TeamID: "T-02", Attempt: 1,
			Marks: manipMarks(83, 80, 72), Penalty: 25, StartAt: at(16, 15, 40), DurationS: 232},

		{ID: "RUN-031", EventID: "E-SPRINT", RobotID: "R-01", TeamID: "T-01", Attempt: 1,
			Marks: marks(100, 96, 90, 100, 60), Penalty: 0, StartAt: at(16, 16, 0), DurationS: 18},
		{ID: "RUN-032", EventID: "E-SPRINT", RobotID: "R-02", TeamID: "T-02", Attempt: 1,
			Marks: marks(100, 92, 88, 100, 58), Penalty: 0, StartAt: at(16, 16, 20), DurationS: 19},

		{ID: "RUN-041", EventID: "E-FREE", RobotID: "R-05", TeamID: "T-01", Attempt: 1,
			Marks: marks(95, 70, 85, 100, 88), Penalty: 0, StartAt: at(16, 17, 0), DurationS: 120},
	}
}

// RobotTeam 返回机器人到参赛队的映射。
func RobotTeam() map[string]string {
	out := make(map[string]string)
	for _, b := range Robots() {
		out[b.ID] = b.TeamID
	}
	return out
}

// JudgeRunIDs 返回批量判分演练所用的跑分编号。
func JudgeRunIDs(n int) []string {
	if n <= 0 {
		n = 1
	}
	out := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, fmt.Sprintf("RUN-%03d", i))
	}
	return out
}

// JudgeChannel 返回默认裁判通道名。
func JudgeChannel() string {
	return "judge-hall-01"
}
