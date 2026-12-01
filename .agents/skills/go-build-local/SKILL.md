---
name: go-build-local
description: 按当前请求在 Workspace _server 编译本机 Go 开发制品，报告真实二进制和启动方式，不自动形成正式发布、标签或部署。
---

# 编译 Go 本地制品

在 Harness 中运行 `node scripts/harness.mjs build --local go-server.local-build --root <Workspace> --project <ID>` 预览开发构建，再附加 `--apply <摘要>`。独立项目在 `--root` 填项目根目录。本机开发构建直接使用当前工作区源码，不需要产品版本或发布标签。

Harness 从项目声明的 Go 模块执行 `go build`，在本轮专用目录生成 `server`（Windows 为 `server.exe`），并返回归档位置和制品清单。适配器读取 Go 工具链的有效目标和宿主，发现交叉编译环境时会列出两者。试运行时从服务成员目录启动归档中的二进制，使服务能找到成员的开发配置。

手动调试可在服务成员运行 `go build -o bin/server ./cmd/server`（Windows 使用 `bin/server.exe`）。包含部署配置的 test、beta 或 release ZIP 使用 Harness 的 `build` 入口构建和收集。
