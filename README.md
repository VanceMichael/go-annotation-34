# roboarena —— 世界人形机器人运动会赛程编排与场景赛计分平台

`roboarena` 是一个纯 Go 实现的后端与命令行工具，覆盖参赛队与机器人登记、
赛项与评分细则设置、场景赛判分编排、计分与排名，以及裁判通道调用。

项目不依赖任何第三方模块，只使用 Go 标准库。

## 业务背景

### 机器人级别

按身高划分级别：身高不足 0.8 米为微型，0.8 至 1.3 米为半尺寸，
1.3 米及以上为全尺寸。机器人登记时的级别必须与身高判定一致。

### 赛项与评分细则

场景赛、精细操作等赛项按评分维度打分，评分细则给出各维度权重，
**权重合计必须为 100**，另设单次跑分的扣分上限。

竞速、自由展示等赛项**不按维度评分细则计分**，因此没有评分细则。
对这类赛项调用按维度计分时，必须返回 `model.ErrRubricMissing`
让调用方据此跳过，**不得因为缺少细则而崩溃或中断整场计分**。
全场计分时，未配置细则的赛项计入 `skipped`，其余赛项照常产出成绩。

单次跑分的最终得分为：

```
原始分 = Σ(维度得分 × 维度权重 / 100)
实际扣分 = min(扣分, 扣分上限)
最终得分 = max(原始分 - 实际扣分, 0)
```

中途退赛的跑分不计入成绩，但仍出现在明细中。

### 排名

成绩由高到低排序；成绩相同时按机器人编号升序，保证排名稳定。
排名结果必须与计分明细中的最好成绩一致。

### 裁判通道与批量判分

提交判分请求时接受调用方的 `context`：调用方设定的超时到达或调用被取消时，
必须立即返回可通过 `errors.Is` 判定的 context 错误。

批量判分逐次提交跑分。**每次调用都必须使用该次调用自己的超时派生独立的
context：某一次调用超时或被取消，不得影响本批次中后续调用的可用超时。**
只有通道耗时不小于自身超时的调用才应当失败。

## 目录结构

```
cmd/arenactl          命令行入口
internal/model        领域模型与哨兵错误
internal/roster       参赛队与机器人登记
internal/scene        赛项设置、评分细则与单次跑分计分
internal/score        成绩汇总与排名
internal/gateway      裁判通道客户端
internal/judge        批量判分编排
internal/report       赛程、奖牌与规模报表
internal/httpapi      HTTP 接口
internal/seed         内置样例数据
internal/cli          arenactl 命令实现
```

## 构建与测试

```bash
export GOTOOLCHAIN=local

go build ./...
go test ./...
go test -race ./...

make build           # 产出 bin/arenactl
make selfcheck       # 构建并运行内置自检
```

## 命令行用法

```bash
arenactl team list
arenactl robot list

arenactl event list
arenactl event show --event E-SCENE-A
arenactl event show --event E-SPRINT          # 未配置评分细则的赛项

arenactl score compute                        # 全场计分，跳过未配置细则的赛项
arenactl score compute --event E-SCENE-A
arenactl score rank --event E-SCENE-A

arenactl judge batch --runs 4 --first-timeout 50ms --rest-timeout 5s \
                     --first-latency 5s --rest-latency 10ms

arenactl report schedule
arenactl report medals
arenactl report scale

arenactl serve --addr 127.0.0.1:8080
arenactl selfcheck
```

`judge batch` 是批量判分的演练命令：首次调用故意让通道耗时超过其超时，
用于演练超时中止；后续调用的超时充足，应当全部成功。
输出中的 `expected_failures` 是按「通道耗时是否不小于自身超时」算出的
预期失败次数，`summary.failures` 是实际失败次数，两者应当相等。

### 退出码约定

| 退出码 | 含义 |
| --- | --- |
| 0 | 成功 |
| 1 | 用法错误或未归类的内部错误 |
| 2 | 参数非法 |
| 3 | 业务冲突（机器人级别与赛项不匹配、跑分不予计分） |
| 4 | 裁判通道被取消或超时 |
| 5 | 资源不存在 |
| 6 | 数据不足或一致性问题（赛项未配置评分细则、计分与明细不一致、排名不稳定） |

## HTTP 接口

```
GET /healthz
GET /api/teams
GET /api/robots
GET /api/events
GET /api/events/{id}
GET /api/events/{id}/score
GET /api/events/{id}/rank
GET /api/report/schedule
GET /api/report/medals
GET /api/report/scale
```

错误响应统一为：

```json
{ "error": { "code": "rubric_missing", "message": "..." } }
```

状态码约定：`404` 资源不存在，`409` 业务冲突，`422` 数据不足或一致性问题，
`400` 参数非法，`502` 裁判通道不可用，`503` 调用被取消或超时，
`500` 未归类的内部错误。

> 说明：HTTP 接口默认不带鉴权，仅面向内网或本地演练环境。若需暴露到公网，
> 必须在前置网关补充身份认证与访问控制。

## 容器运行

```bash
docker build -t roboarena:local .
docker run --rm roboarena:local selfcheck
docker run --rm -p 8080:8080 roboarena:local serve --addr 0.0.0.0:8080
```

镜像基于 `golang:1.22` 构建、`distroless/static` 运行，同时支持
`linux/amd64` 与 `linux/arm64`：

```bash
docker build --platform linux/amd64 -t roboarena:amd64 .
docker build --platform linux/arm64 -t roboarena:arm64 .
```

## 数据来源

内置样例数据（`internal/seed`）包含 5 支参赛队（其中 1 支已退赛）、
6 台机器人、5 个赛项（其中 2 个未配置评分细则）与 12 条跑分记录。
仅用于本地演练，不代表真实赛事数据。
