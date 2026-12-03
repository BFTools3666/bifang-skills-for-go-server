# Go 服务发布配置

发布值由 `configs/config.yaml` 和 `configs/config-test.yaml`、`configs/config-beta.yaml` 或 `configs/config-release.yaml` 合并。配置导出与打包使用同一个 `BIFANG_STAGE`。老项目的正式配置可继续读取 `configs/config-prod.yaml`。启动时由目标环境提供密钥和连接参数，并核对监听、CORS、日志与外部资源。

逐项核对项目已启用的配置，记录项目事实、变量名、变更来源和验收证据。在 Go 成员根运行 `node scripts/harness-release.mjs --output <新文件>` 导出合并配置。正式 ZIP 包含服务二进制和这份配置。验收对照同阶段的配置导出，清单记录包内配置的 SHA-256。

从解包目录按清单启动，例如 `./server -c config.yaml -e release`。运行入口以 `prod` 识别生产环境的旧项目使用 `-e prod`。显式参数优先于运行时的阶段选择变量，受管服务随后读取 `BIFANG_STAGE`、`APP_ENV` 以及包内 `app.env`。按部署环境注入所需的配置值与密钥。自定义启动入口须核对实际参数，并由部署 E2E 记录启动及探针结果。
