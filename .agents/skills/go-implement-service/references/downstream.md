---
name: go-implement-service
description: 在毕方 Harness 中创建或维护 Go/Gin 服务，使用基线探针、配置、持久化和所选基础设施，按真实需求实现领域 API。
---

# Go Server 开发入口

进入 Go 成员，读取 `go.mod`、`configs/config.yaml` 与 `INFRASTRUCTURE.md`，再从实际 handler、service 和 repository 定位改动。新生成项目使用 Go 1.27。运行 `go test ./...` 与 `go run ./cmd/server`。默认监听 `127.0.0.1:8080`。

领域能力按已确认需求实施。需要 GraphQL 或身份时可参考 [GraphQL 参考资产](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-graphql/README.md) 与 [账号参考资产](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-user-api/README.md)。启动与发布前按实际环境核对资源配置。

按 [基础设施选项与接线](infrastructure.md) 和成员根目录的 `INFRASTRUCTURE.md` 核对已选驱动。修改 REST 时按 [Go API 文档](swagger.md) 同步 Swagger 合同。MongoDB 由 `go-server.persistence` 提供原生仓储与验证指引。

实现或维护整包上传与 OTA 服务时，使用 [Go 应用更新服务](../../go-server-app-update/SKILL.md) 核对现有路由、客户端合同和随包验证材料。

涉及自建服务的领域变化时，原型确认后一起评审新增功能、接口和数据定义，再进入实施。
