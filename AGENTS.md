# AGENTS.md — devtron（RexynOps 定制发行版）

> 本文件是本仓库的 AI 入口与硬约束。详细设计与原理在 `RexynDevtron-Develop-Book` 对应章节；这里只保留结论和边界。
> 研发流程：实现改动 → 细节写进书 → **大幅精简后回写本文件**。两者冲突时以书为准，并回头修正本文件。

## 1. 定位与分支

- Devtron OSS 的 fork，是整个项目群的**控制平面单体**：HTTP API、业务域、内置 chart、数据库迁移脚本。
- 定制只落长期分支 **`rexyn-dev`**；基线 `cebc4158b`（2026-11-13，上游 `main`）。
- `origin` = `github.com/chinamcafee/devtron`（可写）；`upstream` = `github.com/devtron-labs/devtron`（只读）。
- 提交信息带作用域：`feat(rexyn): ...` / `fix(rexyn): ...`；上游同步用 **merge**，不用 rebase。
- 生成物冲突（`vendor/`、`wire_gen.go`、`go.sum`）取上游后重新生成，不手工合并。

## 与 RexynOpsProjects 的关系

本项目不是独立的 Devtron 发行版，而是 **RexynOps 的执行层**。`DevtronProjects` 下所有仓库 fork 自上游 Devtron 并做深度二次开发，目的只有一个：把 Devtron 的应用交付与 K8s 集群资源能力，接进 `RexynOpsProjects` 这个"AI 全自主的公有云运维 Agent"。

```text
RexynDesktop（运维工作台 / HITL）
RexynControlPlane（编排 / 策略 / 审批 / 跨云 Provider）
        │  REST API / Webhook / GitOps
Devtron fork（k3s/k8s 应用交付控制平面）   ← 本项目
        │  Argo CD / Helm / K8s API
目标 k3s / k8s 集群
```

- **上游**：保持与 Devtron 官方仓库可同步；定制只落 `rexyn-dev`，不向上游提 PR。
- **下游**：RexynOps 通过 Devtron API（`/orchestrator/...`）、Webhook 与 GitOps 仓库获取事实、触发部署/回滚；RexynDesktop 可将 Devtron Dashboard 作为受管 Web 控制台打开（内置浏览器 / Browser Use），RexynControlPlane 则直接调用 API。
- **分工**：AI 推理、策略与审批、跨云采购、证据与审计在 RexynOps 侧；本项目只做**确定性执行与事实回传**，不内置 RexynOps 的模型与策略，也不替代 Argo CD。
- **契约**：跨边界以 Devtron HTTP API 与 `contracts/error-codes.yaml`（`businessCode`/`params`）为准；RexynOps 不直连 Devtron 数据库。
- **文档**：本仓库的定制与部署细节写在 `RexynDevtron-Develop-Book`；RexynOps 侧的系统设计写在 `RexynOpsProjects/docs/RexynOps-DevDocs`。

**本仓库的角色**：控制平面单体，也是主要集成面——部署、回滚、审批执行最终落到 `/orchestrator/*` 与 Argo CD/Helm；`businessCode` 契约同时服务 Dashboard 与 RexynOps。

## 2. 构建、镜像与部署

```bash
docker build --platform linux/arm64 -t rexyn-devtron/devtron:local .
```

- 镜像前缀统一 `rexyn-devtron/`，主 tag `local`；内置 chart 在 `charts/devtron`。
- 本地部署 values：`../local-values.yaml`（registry 已指向 `rexyn-devtron`）。
- 本地环境：OrbStack k3s `v1.37.2+k3s1` 三节点 `k3s137-1/2/3`（`192.168.139.221 / .212 / .100`），NodePort 30080。
- 部署命令与排障见 Compile 书 `build-overview`、`deploy`。

## 3. 错误响应契约（硬规则）

```go
type ApiError struct {
    HttpStatusCode    int                    `json:"-"`
    Code              string                 `json:"code,omitempty"`          // 不变：HTTP 状态字符串
    BusinessCode      string                 `json:"businessCode,omitempty"`  // 新增
    Params            map[string]interface{} `json:"params,omitempty"`        // 新增
    InternalMessage   string                 `json:"internalMessage,omitempty"`
    UserMessage       interface{}            `json:"userMessage,omitempty"`   // 保持英文
    UserDetailMessage string                 `json:"userDetailMessage,omitempty"`
}
```

1. `code`、`userMessage`、`internalMessage` 的语义**不能改**，只允许新增字段。
2. 业务码只增不改不删；废弃走 `contracts/error-codes.yaml` 的 `status: deprecated` + `replacedBy`。
3. `Params` 只放展示用标量，**禁止** token/password/secret/kubeconfig；写入时自动脱敏并截断 200 字符。
4. `InternalMessage`、日志、审计、数据库**永远保持英文**；中文只由前端按 `businessCode` 渲染。
5. 不要在业务代码里手拼中文错误消息。

## 4. 错误码三层

| 层 | 位置 | 说明 |
| --- | --- | --- |
| L1 出口分档 | `api/restHandler/common/apiError.go` → `WriteJsonResp` | ErrNoRows/冲突/校验/K8s/超时/UNKNOWN，覆盖 100% 响应 |
| L2 高频业务码 | 抛错处显式设置 | 常量在 `internal/util/errorcodes.go` |
| 401 | `internal/middleware/unauthorized_business_code.go` | 给 vendor 中间件写的 401 补 `UNAUTHORIZED`，保留 `code`/`result` |

新增错误码：

```text
1. contracts/error-codes.yaml 增加条目（code/httpStatus/owner/since/summary/params/messages）
2. internal/util/errorcodes.go 增加常量
3. 抛错处设置 BusinessCode（或 NewBusinessApiError）
4. 更新对应 specs/**/*.yaml 的错误示例（至少补 businessCode）
5. go test ./internal/util -run TestErrorCodeRegistry
```

## 5. 提交前必须同步

| 改了什么 | 必须同步 |
| --- | --- |
| `api/restHandler/**`、`api/router/**` | `specs/**`（至少一个文件） |
| `internal/util/errorcodes.go` | `contracts/error-codes.yaml` |

仓库装了 **pre-push** 钩子：

```bash
make hooks                        # 每台机器一次：core.hooksPath=scripts/hooks
SKIP_SPEC_CHECK=1 git push        # 纯重构/注释时显式跳过
SPEC_CHECK_BASE=<sha> SPEC_CHECK_HEAD=<sha> scripts/hooks/pre-push   # 调试
```

边界：钩子只在本机生效、换 clone 要重装、`--no-verify` 可绕过、规则是粗粒度的（不校验具体端点）。

## 6. 数据库迁移

- 迁移脚本在 `scripts/sql`，定制迁移统一 **`900_` 起号**，永不与上游抢号。
- 不改已发布迁移的语义，只追加号段；迁移由 `migrator` 镜像执行。

## 7. 验证命令

```bash
go test ./internal/util/ -run 'TestErrorCodeRegistry|TestUsedErrorCodes|TestSanitizeParams'
go test ./api/restHandler/common/ -run TestWriteJsonResp
go test ./internal/middleware/ -run TestWithUnauthorized
go build ./api/... ./internal/... ./pkg/pipeline/
```

注意：`pkg/pipeline/mock_pipeline` 是上游基线自带的编译问题（`appGroup.AppGroupingRequest` 未定义），与定制无关，不要"修复"。

## 8. 不要做的事

- 不改 `vendor/`；不手改 `wire_gen.go`（用 `make wire`）。
- 不把中文写进 `InternalMessage` 或日志。
- 不复用 `code` 字段装业务码。
- 不在 handler 里直接 `w.Write` 错误 JSON，统一走 `common.WriteJsonResp`。
- 不在 `specs/` 造假码；`businessCode` 必须来自 `contracts/error-codes.yaml`。

## 9. 文档映射

| 主题 | Develop 书 | Compile 书 |
| --- | --- | --- |
| API / 路由 / DTO | `devtron-api`、`recipes` | — |
| 错误码契约 | `backend-error-codes` | — |
| 业务域 | `devtron-domain` | `workflow` |
| wire / 依赖注入 | `devtron-wire` | — |
| 内置 chart | `devtron-inner-charts` | `deploy` |
| 运行时链路 | `runtime-callchain` | `architecture` |
| 构建 / 部署 | — | `build-overview`、`deploy` |

## 10. 本仓库定制登记

| # | 定制 | 上游文件改动 | 新增代码 |
| --- | --- | --- | --- |
| 1 | 后端错误码 `businessCode`/`params` + 出口分档 | `internal/util/ErrorUtil.go`、`api/restHandler/common/apiError.go`、`App.go` + 25 个补码文件 | `contracts/error-codes.yaml`、`internal/util/errorcodes.go`、`internal/middleware/unauthorized_business_code.go` |
| 2 | specs 同步门禁 | `Makefile` | `scripts/hooks/pre-push` |
