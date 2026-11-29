---
name: go-configure-release
description: 按 Go 成员实际配置核对生产参数，从生产覆盖与基线合并出 deploy config 并构建指定平台的本地服务 ZIP。
---

# 配置并打包 Go Server

1. 用 [打包指引表单](references/package-form.json) 确定部署系统、架构及配置来源。发布能力为 `go-server.package`，目标使用 `GOOS/GOARCH`。
2. 从 Go 成员读取 `configs/config.yaml` 与 `configs/config-prod.yaml`。用 `go run ./cmd/release-config --output <临时新文件>` 预览生产合并结果。归档配置仅由基线和生产覆盖合并生成。Git 发布版本取合并后的 `app.version`，部署密钥与依赖由目标环境注入。按 [配置核对约定](references/production-config.md) 检查生产参数。
3. 运行 `go test ./...`，按项目发布流程执行 `go run ./cmd/harness-package <GOOS/GOARCH>`。收集本轮 `dist/server-<系统>-<架构>.zip`，核对二进制、归档中的 `config.yaml` 和版本。在对应目标环境解包启动并检查服务健康状态。
