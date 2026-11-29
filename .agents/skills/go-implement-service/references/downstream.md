---
name: go-implement-service
description: 在毕方 Harness 中创建或维护 Go/Gin 服务，使用基线探针、配置、持久化和所选基础设施，按真实需求实现领域 API。
---

# Go Server 开发入口

进入 Go 成员，读取 `go.mod`、`configs/config.yaml` 与 `INFRASTRUCTURE.md`，再从实际 handler、service 和 repository 定位改动。新生成项目使用 Go 1.27。运行 `go test ./...` 与 `go run ./cmd/server`。默认监听 `127.0.0.1:8080`。

领域能力按已确认需求实施。需要 GraphQL 或身份时可参考 [GraphQL 参考资产](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-graphql/README.md) 与 [账号参考资产](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-user-api/README.md)。启动与发布前按实际环境核对资源配置。

涉及自建服务的领域变化时，原型确认后一起评审新增功能、接口和数据定义，再进入实施。
