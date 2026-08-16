package model

import "errors"

// 哨兵错误。调用方使用 errors.Is 沿错误链判定，不要比较错误文本。
var (
	// ErrUnknownDiscipline 表示赛项类型代码无法识别。
	ErrUnknownDiscipline = errors.New("model: 未知赛项类型")
	// ErrUnknownRobotClass 表示机器人级别代码无法识别。
	ErrUnknownRobotClass = errors.New("model: 未知机器人级别")
	// ErrUnknownCriterion 表示评分维度代码无法识别。
	ErrUnknownCriterion = errors.New("model: 未知评分维度")

	// ErrInvalidTeam 表示参赛队登记非法。
	ErrInvalidTeam = errors.New("model: 参赛队登记非法")
	// ErrInvalidRobot 表示机器人登记非法。
	ErrInvalidRobot = errors.New("model: 机器人登记非法")
	// ErrInvalidEvent 表示赛项设置非法。
	ErrInvalidEvent = errors.New("model: 赛项设置非法")
	// ErrInvalidRun 表示单次跑分记录非法。
	ErrInvalidRun = errors.New("model: 跑分记录非法")

	// ErrTeamNotFound 表示参赛队不存在。
	ErrTeamNotFound = errors.New("model: 参赛队不存在")
	// ErrRobotNotFound 表示机器人不存在。
	ErrRobotNotFound = errors.New("model: 机器人不存在")
	// ErrEventNotFound 表示赛项不存在。
	ErrEventNotFound = errors.New("model: 赛项不存在")

	// ErrRubricMissing 表示赛项未配置评分细则。
	ErrRubricMissing = errors.New("model: 赛项未配置评分细则")
	// ErrRubricInvalid 表示评分细则权重不合法。
	ErrRubricInvalid = errors.New("model: 评分细则权重不合法")
	// ErrClassMismatch 表示机器人级别与赛项要求不匹配。
	ErrClassMismatch = errors.New("model: 机器人级别与赛项不匹配")
	// ErrRunRejected 表示该次跑分不予计分。
	ErrRunRejected = errors.New("model: 跑分不予计分")

	// ErrScoreMismatch 表示计分结果与明细不一致。
	ErrScoreMismatch = errors.New("model: 计分结果与明细不一致")
	// ErrRankUnstable 表示排名结果不稳定。
	ErrRankUnstable = errors.New("model: 排名结果不稳定")

	// ErrJudgeChannelUnavailable 表示裁判通道不可用。
	ErrJudgeChannelUnavailable = errors.New("model: 裁判通道不可用")
	// ErrJudgeChannelThrottled 表示裁判通道限流。
	ErrJudgeChannelThrottled = errors.New("model: 裁判通道限流")
)
