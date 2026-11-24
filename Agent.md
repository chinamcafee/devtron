# Agent.md — devtron（RexynOps 定制发行版）

> 给 AI 编码代理的工作约定。动手前先读完本文件；与上游 `CONTRIBUTING.md` 冲突时，以本文件为准。

## 1. 仓库定位与分支

- 这是 Devtron OSS 的 fork，定制只落在长期分支 **`rexyn-dev`**。
- `origin` = `github.com/chinamcafee/devtron`（可写）；`upstream` = `github.com/devtron-labs/devtron`（只读）。
- 提交信息带作用域：`feat(rexyn): ...` / `fix(rexyn): ...`。
- 上游同步用 **merge**，不用 rebase：`git merge upstream/main`。

## 2. 错误响应契约（硬规则）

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

1. **`code`、`userMessage`、`internalMessage` 的语义不能改**，只允许新增字段。
2. 业务码只增不改不删；废弃走 `contracts/error-codes.yaml` 的 `status: deprecated` + `replacedBy`。
3. `Params` 只放展示用标量（string/number/bool），**禁止** token/password/secret/kubeconfig；写入时会自动脱敏并截断 200 字符。
4. `InternalMessage`、日志、审计、数据库**永远保持英文**；中文只在响应序列化后的 `userMessage`（前端负责）。
5. 不要在业务代码里手动拼中文错误消息。

## 3. 错误码三层

| 层 | 位置 | 说明 |
| --- | --- | --- |
| L1 出口分档 | `api/restHandler/common/apiError.go` → `WriteJsonResp` | ErrNoRows/冲突/校验/K8s/超时/UNKNOWN，覆盖 100% 响应 |
| L2 高频业务码 | 抛错处显式设置 | `util.ErrCodeAppNotFound` 等，常量在 `internal/util/errorcodes.go` |
| 401 | `internal/middleware/unauthorized_business_code.go` | 拦截 vendor 中间件写的 401，补 `UNAUTHORIZED`，保留 `code`/`result` |

新增错误码的完整步骤：

```text
1. contracts/error-codes.yaml 增加条目（code/httpStatus/owner/since/summary/params/messages）
2. internal/util/errorcodes.go 增加常量
3. 抛错处设置 BusinessCode（或 NewBusinessApiError）
4. 更新对应的 specs/**/*.yaml 错误示例（至少补 businessCode）
5. go test ./internal/util -run TestErrorCodeRegistry
```

## 4. 提交前必须同步的两件事

| 改了什么 | 必须同步 |
| --- | --- |
| `api/restHandler/**`、`api/router/**` | `specs/**`（至少一个文件，补齐 `businessCode`） |
| `internal/util/errorcodes.go` | `contracts/error-codes.yaml` |

本仓库装了 **pre-push** 钩子做拦截：

```bash
make hooks                        # 每台机器一次，设置 core.hooksPath=scripts/hooks
SKIP_SPEC_CHECK=1 git push        # 纯重构/注释时显式跳过
SPEC_CHECK_BASE=<sha> SPEC_CHECK_HEAD=<sha> scripts/hooks/pre-push   # 调试钩子
```

钩子的边界（不要误以为它是强制门禁）：

- 只在本机生效，换 clone / 换机器要重新 `make hooks`；
- `--no-verify` 可绕过；
- 规则是粗粒度的（碰了 handler 就要求 specs 有改动），不校验具体端点。

## 5. 验证命令

```bash
go test ./internal/util/ -run 'TestErrorCodeRegistry|TestUsedErrorCodes|TestSanitizeParams'
go test ./api/restHandler/common/ -run TestWriteJsonResp
go test ./internal/middleware/ -run TestWithUnauthorized
go build ./api/... ./internal/... ./pkg/pipeline/
```

注意：`pkg/pipeline/mock_pipeline` 是上游基线自带的编译问题（`appGroup.AppGroupingRequest` 未定义），与定制无关，不要试图"修复"。

## 6. 不要做的事

- 不要修改 `vendor/`（`go mod vendor` 会覆盖）；不要手改 `wire_gen.go`（用 `make wire`）。
- 不要把中文写进 `InternalMessage` 或日志。
- 不要复用 `code` 字段装业务码。
- 不要在 handler 里直接 `w.Write` 错误 JSON，统一走 `common.WriteJsonResp`。
- 不要在 `specs/` 里造假码；`businessCode` 必须来自 `contracts/error-codes.yaml`。

## 7. 文档同步

后端行为变化后，同步更新 `RexynDevtron-Develop-Book/Tutorial-DevelopDevtron`：

| 主题 | 章节 |
| --- | --- |
| 错误码契约、字段设计、登记表 | `backend-error-codes` |
| API 层与路由 | `devtron-api` |
| 本地开发循环 | `dev-workflow` |
