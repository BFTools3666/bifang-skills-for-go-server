# Go 服务发布配置

发布值由 `configs/config.yaml` 和 `configs/config-test.yaml`、`configs/config-beta.yaml` 或 `configs/config-release.yaml` 合并。配置导出与打包使用同一个 `BIFANG_STAGE`。老项目的正式配置可继续读取 `configs/config-prod.yaml`。启动时由目标环境提供密钥和连接参数，并核对监听、CORS、日志与外部资源。

逐项核对项目已启用的配置，记录项目事实、变量名、变更来源和验收证据。在 Go 成员根运行 `node scripts/harness-release.mjs --output <新文件>` 导出合并配置。生产 ZIP 包含服务二进制和这份配置。验证配置权限、与本次 `BIFANG_STAGE` 一致的 `app.env` 及 `app.version`，并在实际目标运行必要探针。
