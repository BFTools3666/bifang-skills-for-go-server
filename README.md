# bifang-skills-for-go-server

提供 Go/Gin 中性服务与上游快照。数据库、缓存、服务器推送、消息队列、日志与对象存储可以按实际需求选择。支持持久化、GraphQL、投递、进程、文件操作和本地发布制品。

- [能力登记](pack.json)
- [工程接线](.agents/skills/go-implement-service/SKILL.md)
- [构建与交付](.agents/skills/go-configure-release/SKILL.md)

从同级 [bifang-harness](https://github.com/BFTools3666/bifang-harness) 执行 `node scripts/harness.mjs load --select go-server.adapter`。创建与后续工程管理走 Harness 生命周期。工作区之外可使用 `--packs-dir` 指向包含本项目的父目录。

项目如需为调用方准备 Logo 或图标资源，使用 [Harness 的 ui.identity](https://github.com/BFTools3666/bifang-harness/blob/main/.agents/skills/bifang-ui-identity/SKILL.md)。

本包源自 [Web / Extension Harness 模板](https://github.com/BFTools3666/bifang-web-extension-harness-template/tree/ba9f7d1be6b33c6f6b80e172f24cd6b3ae8114c1)。源码保留原有中英文许可。
