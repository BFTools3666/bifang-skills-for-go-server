# Go 服务的 Swagger 合同

Go/Gin 基线通过 `/swagger/index.html` 提供 Swagger UI，页面读取 `/swagger/doc.json`。先从项目的 `internal/api/router.go` 和 `cmd/server/main.go` 确认路由、文档注册及适用的访问控制。

REST 接口变更时，先同步 handler 的 Swag 注解，包括 method、path、参数、认证、响应和错误。应用标识和说明来自入口注解。然后在 Go 成员目录用 `go.mod` 中的 `github.com/swaggo/swag` 实际版本重新生成 `docs/`。当前模板的命令如下。

```sh
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/server/main.go -o docs --parseDependency --parseInternal
```

显式版本让命令行工具在独立模块上下文运行。检查生成的 `docs.go`、`swagger.json` 和 `swagger.yaml` 与本次接口变化一致。启动实际服务验证页面与 JSON 可读，对照至少一条变化路由的真实请求、状态码和响应，再验证相关权限。已有项目沿用其已声明的生成命令和文档路径。 [Swag 的注解和生成选项](https://github.com/swaggo/swag/tree/v1.16.6#declarative-comments-format)
