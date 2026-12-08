---
name: go-configure-release
description: 按 Go 成员实际配置核对生产参数，从生产覆盖与基线合并出 deploy config 并构建指定平台的本地服务 ZIP。
---

# 配置并打包 Go Server

1. 用 [打包指引表单](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-configure-release/references/package-form.json) 确定部署系统、架构及配置来源。发布能力为 `go-server.package`，目标使用 `GOOS/GOARCH`。
2. 从 Go 成员读取 `configs/config.yaml` 和当前发布阶段的 `configs/config-test.yaml`、`configs/config-beta.yaml` 或 `configs/config-release.yaml`。以对应的 `BIFANG_STAGE` 运行 `node scripts/harness-release.mjs --output <临时新文件>` 预览，用 `node scripts/harness-release.mjs --version` 读取合并后的 `app.version`。按 [配置核对约定](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-configure-release/references/production-config.md) 检查部署参数。
3. 从发布标签打包时使用 `build --root <Workspace> --project <ID> --tag <标签> --stage <阶段> --capability go-server.package --target <GOOS/GOARCH>`。从指定本地提交打正式包时使用 `build --root <Workspace> --project <ID> --local go-server.package --commit <SHA> --stage release --target <GOOS/GOARCH>`。核对预览并附加 `--apply <摘要>` 执行。Harness 以同一阶段调用成员的打包入口。成员的原始 ZIP 位于 `dist/`，test 文件名以 `server-test-` 开头，beta 文件名以 `server-beta-` 开头，release 文件名以 `server-` 开头。
4. 使用 Harness 返回的归档路径和制品清单交付。验收核对 ZIP 根目录的 `server` 或 `server.exe`、二进制实际目标、`config.yaml` 及其与阶段合并配置的一致性。清单记录服务启动参数和环境选择顺序。选择制品 E2E 后在目标或等效环境中解包、提供运行依赖并核对健康探针。

成员打包入口为 `scripts/harness-release.mjs`，它同时导出各阶段（含 `config-test.yaml`）的合并配置供验收比对。

成员声明[随包公开验证材料](https://github.com/BFTools3666/bifang-skills-for-release/blob/main/.agents/skills/bifang-release-workflow/references/public-verification.md)时，Harness 将匹配的文件与原始服务制品合并，使用归档副本验收并记录各公开指纹。`--apply` 后确认 `manifest` 的 `verification.artifacts` 中 `publicVerification` 列出每个声明文件，缺失时停止交付。部署时使用归档副本并保留包内目录。
