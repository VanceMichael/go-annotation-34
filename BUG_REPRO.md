# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

全场计分直接崩了，赛务后台一按「出成绩」进程就挂。

```
$ ./arenactl score compute
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x2 addr=0x0 pc=0x...]

goroutine 1 [running]:
...
$ echo $?
2
```

样例数据里 5 个赛项，其中竞速（E-SPRINT）和自由展示（E-FREE）不按维度评分细则打分，本来就没有细则。按 README，对这类赛项调用按维度计分应该返回「赛项未配置评分细则」让调用方跳过，全场计分照常产出其余赛项的成绩、把它们计入 `skipped`，不该崩。

单独点这两个赛项也崩：

```
$ ./arenactl score compute --event E-SPRINT
panic: runtime error: invalid memory address or nil pointer dereference
$ echo $?
2
```

`GET /api/events/E-SPRINT/score` 一样把 HTTP 服务整个带崩。`report medals` 因为要遍历全部赛项，也崩。

对照现象：

- 有细则的赛项完全正常：`score compute --event E-SCENE-A` 退出码 0，能出成绩。
- `event show --event E-SPRINT` 也正常，而且它自己就明明白白输出 `"scored": false` —— 系统知道这个赛项没有细则，可一去计分就崩。
- `score rank --event E-SCENE-B` 正常出排名。

帮我修好，让未配置评分细则的赛项如实返回哨兵错误、全场计分不中断。已有测试跑一遍不要有回归。

## 含 Bug 版本

- 仓库：VanceMichael/go-annotation-34
- 仓库地址：https://github.com/VanceMichael/go-annotation-34.git
- parent SHA：91a886113434700594e06748b6f2d2dcec3a7801

## 复现步骤

```bash
git clone -- https://github.com/VanceMichael/go-annotation-34.git bug-repro
cd bug-repro
git checkout --detach 91a886113434700594e06748b6f2d2dcec3a7801
go test ./internal/scene/ ./internal/score/ ./internal/cli/ -run "TestScoreWithoutRubricReturnsSentinel|TestScoreWithoutRubricAcrossRuns|TestComputeSkipsEventWithoutRubric|TestComputeAllScoresRemainingEvents|TestCLIScoreComputeSkipsUnscoredEvents" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/scene/ ./internal/score/ ./internal/cli/ -run "TestScoreWithoutRubricReturnsSentinel|TestScoreWithoutRubricAcrossRuns|TestComputeSkipsEventWithoutRubric|TestComputeAllScoresRemainingEvents|TestCLIScoreComputeSkipsUnscoredEvents" -count=1
--- FAIL: TestScoreWithoutRubricReturnsSentinel (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x506e1a]

goroutine 18 [running]:
testing.tRunner.func1.2({0x522ea0, 0x642700})
	/usr/local/go/src/testing/testing.go:1631 +0x24a
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x377
panic({0x522ea0?, 0x642700?})
	/usr/local/go/src/runtime/panic.go:770 +0x132
roboarena/internal/scene.(*Rubric).Validate(0x544c17?)
	/app/internal/scene/scene.go:23 +0x1a
roboarena/internal/scene.Score({{0x544cb8, 0x8}, {0x5467e9, 0xe}, {0x54488e, 0x6}, {0x544332, 0x4}, 0x0, 0x3}, ...)
	/app/internal/scene/scene.go:138 +0x96
roboarena/internal/scene_test.TestScoreWithoutRubricReturnsSentinel(0xc0001c84e0)
	/app/internal/scene/scene_test.go:40 +0x218
testing.tRunner(0xc0001c84e0, 0x5510c8)
	/usr/local/go/src/testing/testing.go:1689 +0xfb
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x390
FAIL	roboarena/internal/scene	0.057s
--- FAIL: TestComputeSkipsEventWithoutRubric (0.01s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x5072da]

goroutine 5 [running]:
testing.tRunner.func1.2({0x5253a0, 0x645700})
	/usr/local/go/src/testing/testing.go:1631 +0x24a
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x377
panic({0x5253a0?, 0x645700?})
	/usr/local/go/src/runtime/panic.go:770 +0x132
roboarena/internal/scene.(*Rubric).Validate(0x547550?)
	/app/internal/scene/scene.go:23 +0x1a
roboarena/internal/scene.Score({{0x5475e9, 0x8}, {0x54912a, 0xe}, {0x5471b5, 0x6}, {0x546d5e, 0x4}, 0x0, 0x3}, ...)
	/app/internal/scene/scene.go:138 +0x96
roboarena/internal/score.Compute({{0x5475e9, 0x8}, {0x54912a, 0xe}, {0x5471b5, 0x6}, {0x546d5e, 0x4}, 0x0, 0x3}, ...)
	/app/internal/score/score.go:52 +0x258
roboarena/internal/score_test.TestComputeSkipsEventWithoutRubric(0xc00019c1a0)
	/app/internal/score/score_test.go:25 +0x11b
testing.tRunner(0xc00019c1a0, 0x553810)
	/usr/local/go/src/testing/testing.go:1689 +0xfb
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x390
FAIL	roboarena/internal/score	0.065s
--- FAIL: TestCLIScoreComputeSkipsUnscoredEvents (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x69ccba]

goroutine 19 [running]:
testing.tRunner.func1.2({0x6e4460, 0x995170})
	/usr/local/go/src/testing/testing.go:1631 +0x24a
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x377
panic({0x6e4460?, 0x995170?})
	/usr/local/go/src/runtime/panic.go:770 +0x132
roboarena/internal/scene.(*Rubric).Validate(0x734cc1?)
	/app/internal/scene/scene.go:23 +0x1a
roboarena/internal/scene.Score({{0x734e5d, 0x8}, {0x737878, 0xe}, {0x7347c2, 0x6}, {0x734159, 0x4}, 0x0, 0x3}, ...)
	/app/internal/scene/scene.go:138 +0x96
roboarena/internal/score.Compute({{0x734e5d, 0x8}, {0x737878, 0xe}, {0x7347c2, 0x6}, {0x734159, 0x4}, 0x0, 0x3}, ...)
	/app/internal/score/score.go:52 +0x258
roboarena/internal/score.ComputeAll({0xc00015ab60, 0x5, 0x5?}, {0xc000137508, 0xc, 0xc})
	/app/internal/score/score.go:81 +0x172
roboarena/internal/cli.(*app).runScoreCompute(0xc000207dd8, 0xc000164a80, {0xc000125280, 0x0, 0x0})
	/app/internal/cli/app.go:342 +0x98b
roboarena/internal/cli.(*app).runScore(0xc000056dd8, {0xc000125280, 0x1, 0x1})
	/app/internal/cli/app.go:287 +0xf9
roboarena/internal/cli.(*app).route(0xc000042608?, {0xc000125270, 0x30?, 0x6d0e20?})
	/app/internal/cli/app.go:130 +0x187
roboarena/internal/cli.Run({0xc000125260?, 0x7e5240?, 0xf?}, {0x7bdac0?, 0xc000125200?}, {0x7bdac0?, 0xc000125230?})
	/app/internal/cli/app.go:91 +0x85
roboarena/internal/cli_test.run(0xc00015a820, {0xc000042710, 0x2, 0x7e5240?})
	/app/internal/cli/app_test.go:15 +0x127
roboarena/internal/cli_test.TestCLIScoreComputeSkipsUnscoredEvents(0xc00015a820)
	/app/internal/cli/app_test.go:36 +0x6a
testing.tRunner(0xc00015a820, 0x7676c8)
	/usr/local/go/src/testing/testing.go:1689 +0xfb
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x390
FAIL	roboarena/internal/cli	0.049s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/scene/ ./internal/score/ ./internal/cli/ -run "TestScoreWithoutRubricReturnsSentinel|TestScoreWithoutRubricAcrossRuns|TestComputeSkipsEventWithoutRubric|TestComputeAllScoresRemainingEvents|TestCLIScoreComputeSkipsUnscoredEvents" -count=1
--- FAIL: TestScoreWithoutRubricReturnsSentinel (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x10ea3c]

goroutine 6 [running]:
testing.tRunner.func1.2({0x135dc0, 0x2537e0})
	/usr/local/go/src/testing/testing.go:1631 +0x1c4
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x33c
panic({0x135dc0?, 0x2537e0?})
	/usr/local/go/src/runtime/panic.go:770 +0x124
roboarena/internal/scene.(*Rubric).Validate(0x157a86?)
	/app/internal/scene/scene.go:23 +0x1c
roboarena/internal/scene.Score({{0x157b27, 0x8}, {0x1597cb, 0xe}, {0x157796, 0x6}, {0x157246, 0x4}, 0x0, 0x3}, ...)
	/app/internal/scene/scene.go:138 +0xb4
roboarena/internal/scene_test.TestScoreWithoutRubricReturnsSentinel(0x400009c4e0)
	/app/internal/scene/scene_test.go:40 +0x1e4
testing.tRunner(0x400009c4e0, 0x163ff0)
	/usr/local/go/src/testing/testing.go:1689 +0xec
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x318
FAIL	roboarena/internal/scene	0.005s
--- FAIL: TestComputeSkipsEventWithoutRubric (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x10eecc]

goroutine 6 [running]:
testing.tRunner.func1.2({0x1362a0, 0x2537e0})
	/usr/local/go/src/testing/testing.go:1631 +0x1c4
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x33c
panic({0x1362a0?, 0x2537e0?})
	/usr/local/go/src/runtime/panic.go:770 +0x124
roboarena/internal/scene.(*Rubric).Validate(0x15839f?)
	/app/internal/scene/scene.go:23 +0x1c
roboarena/internal/scene.Score({{0x158438, 0x8}, {0x15a0ec, 0xe}, {0x15809d, 0x6}, {0x157c52, 0x4}, 0x0, 0x3}, ...)
	/app/internal/scene/scene.go:138 +0xb4
roboarena/internal/score.Compute({{0x158438, 0x8}, {0x15a0ec, 0xe}, {0x15809d, 0x6}, {0x157c52, 0x4}, 0x0, 0x3}, ...)
	/app/internal/score/score.go:52 +0x1b8
roboarena/internal/score_test.TestComputeSkipsEventWithoutRubric(0x400009c4e0)
	/app/internal/score/score_test.go:25 +0x14c
testing.tRunner(0x400009c4e0, 0x164710)
	/usr/local/go/src/testing/testing.go:1689 +0xec
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x318
FAIL	roboarena/internal/score	0.008s
--- FAIL: TestCLIScoreComputeSkipsUnscoredEvents (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered]
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x26fd5c]

goroutine 6 [running]:
testing.tRunner.func1.2({0x2c3200, 0x5721d0})
	/usr/local/go/src/testing/testing.go:1631 +0x1c4
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x33c
panic({0x2c3200?, 0x5721d0?})
	/usr/local/go/src/runtime/panic.go:770 +0x124
roboarena/internal/scene.(*Rubric).Validate(0x3138b6?)
	/app/internal/scene/scene.go:23 +0x1c
roboarena/internal/scene.Score({{0x313a36, 0x8}, {0x31653a, 0xe}, {0x313462, 0x6}, {0x312e0d, 0x4}, 0x0, 0x3}, ...)
	/app/internal/scene/scene.go:138 +0xb4
roboarena/internal/score.Compute({{0x313a36, 0x8}, {0x31653a, 0xe}, {0x313462, 0x6}, {0x312e0d, 0x4}, 0x0, 0x3}, ...)
	/app/internal/score/score.go:52 +0x1b8
roboarena/internal/score.ComputeAll({0x400012c9c0, 0x5, 0x5?}, {0x400010f508, 0xc, 0xc})
	/app/internal/score/score.go:81 +0x12c
roboarena/internal/cli.(*app).runScoreCompute(0x400014ddc8, 0x400006eac0, {0x400007f280, 0x0, 0x0})
	/app/internal/cli/app.go:342 +0x7ec
roboarena/internal/cli.(*app).runScore(0x4000059dc8, {0x400007f280, 0x1, 0x1})
	/app/internal/cli/app.go:287 +0xfc
roboarena/internal/cli.(*app).route(0x0?, {0x400007f270, 0x4000059df8?, 0x27ea78?})
	/app/internal/cli/app.go:130 +0x1c8
roboarena/internal/cli.Run({0x400007f260?, 0x547f80?, 0xe0?}, {0x39d440?, 0x400007f200?}, {0x39d440?, 0x400007f230?})
	/app/internal/cli/app.go:91 +0x68
roboarena/internal/cli_test.run(0x400012c680, {0x4000059f08, 0x2, 0x3c3d39?})
	/app/internal/cli/app_test.go:15 +0x100
roboarena/internal/cli_test.TestCLIScoreComputeSkipsUnscoredEvents(0x400012c680)
	/app/internal/cli/app_test.go:36 +0x60
testing.tRunner(0x400012c680, 0x346210)
	/usr/local/go/src/testing/testing.go:1689 +0xec
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x318
FAIL	roboarena/internal/cli	0.006s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试与全量回归在 linux/amd64、linux/arm64 双架构下均通过。
对未配置评分细则的赛项计分返回非 nil 错误，可通过 errors.Is 判定为 model.ErrRubricMissing，且不发生 panic；任意跑分记录都返回同一个哨兵错误。
全场计分把未配置细则的赛项计入 skipped 并继续完成其余赛项：样例数据下计分赛项 3 个、跳过 2 个，退出码 0。
单独对未配置细则的赛项计分时 CLI 退出码为 6，HTTP 侧返回 422。
已配置细则赛项的计分结果、排名与奖牌榜保持不变；跑分记录本身非法时仍先返回 model.ErrInvalidRun。
