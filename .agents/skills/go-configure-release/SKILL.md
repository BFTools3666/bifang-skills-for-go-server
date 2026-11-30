---
name: go-configure-release
description: 按 Go 成员实际配置核对生产参数，从生产覆盖与基线合并出 deploy config 并构建指定平台的本地服务 ZIP。
---

# 配置并打包 Go Server

1. 用 [打包指引表单](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-configure-release/references/package-form.json) 确定部署系统、架构及配置来源。发布能力为 `go-server.package`，目标使用 `GOOS/GOARCH`。
2. 从 Go 成员读取 `configs/config.yaml` 和当前发布阶段的 `configs/config-beta.yaml` 或 `configs/config-release.yaml`。以对应的 `BIFANG_STAGE` 运行 `node scripts/harness-release.mjs --output <临时新文件>` 预览，用 `node scripts/harness-release.mjs --version` 读取合并后的 `app.version`。按 [配置核对约定](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-configure-release/references/production-config.md) 检查部署参数。
3. 单元测试通过后，以同一发布阶段执行 `node scripts/harness-release.mjs <GOOS/GOARCH>`。核对归档的二进制、`config.yaml` 和版本。beta 归档以 `server-beta-` 开头，正式归档以 `server-` 开头。按本次门禁选择执行目标环境启动和健康检查。

已有项目保留原发布入口时，在 Go 成员目录运行 `go run ./cmd/release-config --output <临时新文件>` 预览配置。Harness 根据项目中的实际入口读取版本和打包。
