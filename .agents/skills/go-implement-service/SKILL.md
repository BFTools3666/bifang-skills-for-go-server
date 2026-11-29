---
name: go-implement-service
description: 在毕方项目创建或维护 Go、Gin API 服务时使用。提供 REST 和 GraphQL 接线、配置探针、GORM 与 SQLite 持久化，并按需选择外部基础设施。
---

# Go Server 工程接线

- 创建选择 `go-server.adapter`。Go 成员为 `<projectId>_server`，可独立创建，也可与前端同选。入口为 `cmd/server`，默认使用本机回环、SQLite、内存缓存和控制台日志。
- 若选择外部基础设施，按生成的 `INFRASTRUCTURE.md` 补齐真实配置、运行 `go mod tidy` 并验证当前驱动。模板附带该驱动的实现与配置。
- 生成的 Go 成员使用 Go 1.27，由 [中性清单](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/neutral-dependencies/go.mod) 和 Go 校验和文件提供基础依赖。按所选基础设施补齐依赖后运行 `go test ./...` 和 `go run ./cmd/server`。通过 `GET /healthz` 和 `GET /api/v1/system/health-check` 验证中性基线。
- handler 解码与映射，领域规则归 service，持久化归 repository。Go 服务按实际契约选择 HTTP/GraphQL，前端通过接口接线。

自建服务新增或修改领域能力时，原型确认后的评审须覆盖业务规则、接口、数据结构、兼容影响与适用迁移。跟随项目的变更流程提交同一版定义，经确认后实施。具体做法沿用 [自建服务端评审](https://github.com/BFTools3666/bifang-web-extension-harness-template/blob/ba9f7d1be6b33c6f6b80e172f24cd6b3ae8114c1/docs/WORKSPACE_TEMPLATE.md#自建服务端评审)。

服务选项归 `adapterOptions.go-server`，支持 `serverDatabase`、`serverCache`、`serverPush`、`serverMq`、`serverLog` 与 `serverStorage`。完整值与默认项见 [选项表](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/scripts/scaffold/options.json)。

本包附带 [源 Go 快照说明](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/UPSTREAM.json)、[GraphQL 引导](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-graphql/README.md) 和 [账号引导](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-user-api/README.md)。
