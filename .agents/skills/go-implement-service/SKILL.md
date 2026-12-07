---
name: go-implement-service
description: 在毕方项目创建或维护 Go、Gin API 服务时使用。提供 REST 和 GraphQL 接线、配置探针、GORM 与 SQLite 持久化，并按需选择外部基础设施。
---

# Go Server 工程接线

- 创建选择 `go-server.adapter`。Go 成员为 `<projectId>_server`，可独立创建，也可与前端同选。入口为 `cmd/server`，默认使用本机回环、SQLite、内存缓存和控制台日志。
- 选型时读取 [基础设施选项与接线](references/infrastructure.md)。选择外部基础设施后，按生成的 `INFRASTRUCTURE.md` 补齐当前驱动配置、运行 `go mod tidy` 并验证实际接线。
- 生成的 Go 成员使用 Go 1.27，由 [中性清单](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/neutral-dependencies/go.mod) 和 Go 校验和文件提供基础依赖。按所选基础设施补齐依赖后运行 `go test ./...` 和 `go run ./cmd/server`。通过 `GET /healthz` 和 `GET /api/v1/system/health-check` 验证中性基线。
- handler 解码与映射，领域规则归 service，持久化归 repository。Go 服务按实际契约选择 HTTP/GraphQL，前端通过接口接线。
- REST 变更按 [Go API 文档](references/swagger.md) 维护 Swagger 合同，启动服务核对实际路由。

新增或修改领域能力时，向 Harness 项目经理交回实际业务规则、接口、数据结构、兼容影响和适用迁移，使用交接的确认结果实施。

用 `form add --workspace-members --phase details --select go-server.adapter`（或新建时的 `form create --workspace-members --phase details --select go-server.adapter`）读取数据库、缓存、推送、消息队列、日志和对象存储选项。值与默认项由 [创建表单](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/references/creation-form.json) 提供，框架接线读取 `adapterOptions.go-server`。

本包附带 [Go 基线文件清单](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/BASELINE.json)、[GraphQL 引导](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-graphql/README.md) 和 [账号引导](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-user-api/README.md)。
