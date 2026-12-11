# <project_id>

Example Service（示例服务）。

本仓库是中性 Go 后端服务脚手架：只提供进程生命周期、配置、日志、统一响应体、错误契约、多语言、泛型仓储与健康检查，不包含任何业务假设。

## 技术基线

- Go `>= 1.27.0`
- Gin 作为 HTTP 框架
- GORM 作为数据访问层，支持 sqlite / mysql / postgres
- Viper 负责分层配置，logrus + lumberjack 负责日志
- validator/v10 负责请求字段校验，go-playground 的 tag 名映射到 json 字段名
- 雪花算法负责主键，soft_delete 负责逻辑删除

## 目录结构

```text
cmd/server            进程入口
internal/bootstrap    组件装配与 HTTP 服务端
internal/api          HTTP 引擎与路由装配
internal/api/v1       v1 版本模块与路由
internal/middleware   请求追踪、语言协商、访问日志、错误恢复、跨域、限流
internal/apperr       统一错误类型与错误码
internal/config       分层配置加载与校验
internal/constant     跨层常量
internal/database     数据库连接、连接池与迁移
internal/model        实体基础结构与标识类型
internal/repository   泛型数据访问仓储
internal/service      用例编排层（中性脚手架为空，仅 .gitkeep 占位）
internal/pkg/*        可复用基础包
configs               基线配置与环境配置
```

`internal/service/` 是用例编排层。Git 通过 `.gitkeep` 保留模板中的空目录，Node.js 脚手架会将它随服务基线复制到生成项目。
在 Harness 中用 `node scripts/harness.mjs verify --root <项目根>` 核对受管能力及 Go 成员接线。

## 快速开始

```bash
go mod download
go build ./...
go test ./...
go run ./cmd/server -e dev
```

服务默认监听 `0.0.0.0:8080`。

```bash
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/api/v1/system/health-check
```

## 接口契约

接口固定为 HTTP API，交付平台固定为 Linux；两者持久记录在 `.harness/go-service-profile.json`。

响应遵循 HTTP 语义（RFC 9110），由 `internal/pkg/response` 统一写出：

| 场景 | 状态码与形状 |
|---|---|
| 读取 / 更新 | `200`，直接返回资源 JSON，不套信封 |
| 创建 | `201`，返回新资源，有独立地址时带 `Location` |
| 无返回内容 | `204`，无响应体 |
| 页码分页 | `200`，`?page=1&pageSize=20` → `{"items":[...],"page":1,"pageSize":20,"totalSize":N,"totalPages":M}` |
| 游标分页 | `200`，`?pageSize=20&pageToken=...` → `{"items":[...],"pageSize":20,"nextPageToken":"..."}`（最后一页省略令牌） |
| 失败 | RFC 9457 `application/problem+json`：`{"type":"about:blank","title":"Not Found","status":404,"detail":"<本地化说明>","instance":"/api/v1/...","code":"resource.notFound","requestId":"..."}` |

- `items` 永不为 `null`；`pageSize` 缺省 20、上限 100；排序用 AIP-132 语义的 `orderBy=created_at desc,name`，只接受白名单列。
- 列表响应带 RFC 8288 `Link` 头：页码分页给 `first`/`prev`/`next`/`last`，游标分页给 `next`。
- 错误码用 `.` 分隔层级，段内多词用 camelCase（如 `auth.token.expired`、`route.notFound`）；字段校验失败返回 `422`，`errors` 数组逐项给出 `pointer`（JSON Pointer）、`code` 与本地化 `detail`。`WithExtra` 的附加信息作为扩展成员平铺输出。 用旧合同生成的服务按 [接口合同迁移记录](https://github.com/BFTools3666/bifang-skills-for-react/blob/main/.agents/skills/web-review-api-contract/references/contract-migrations.md) 迁移。
- 响应头：所有响应带 `X-Request-Id`（合法客户端值原样回显）与 `X-Content-Type-Options: nosniff`；启用多语言时带 `Content-Language` 与 `Vary`；`401` 带 `WWW-Authenticate: Bearer`（令牌无效时加 `error="invalid_token"`）；`429` 带 `Retry-After`；`405` 带 `Allow`；令牌与账号资料响应带 `Cache-Control: no-store`。
- 语言按 `X-Lang` → `Accept-Language` → 查询参数协商。

中间件顺序是固定契约，不得调整：

```text
RequestID → Locale（条件 I18N.Enabled）→ Logger → ErrorHandler → CORS（条件）→ RateLimit（条件）
```

Logger 必须位于 ErrorHandler 外层，panic 被恢复后才能拿到真实状态码并落访问日志。

## 配置

配置按以下优先级生效，后者覆盖前者：

1. `configs/config.yaml` 基线配置
2. `configs/config-{env}.yaml` 环境配置（深合并）
3. `APP_*` 环境变量
4. 代码默认值

生成项目的环境解析顺序为 `-e/--env` > `BIFANG_STAGE` > `APP_ENV` > `app.env` > `dev`。阶段值为 `dev`、`test`、`beta` 和 `release`。

## 状态

`productDefinitionRequired=true`：本脚手架尚未定义产品边界，产品目的、核心输入输出、业务规则与成功标准必须在切换到本目录后通过 `$go-define-product` 提出。
