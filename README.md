# bifang-skills-for-go-server

提供 Go/Gin 中性服务与上游快照。数据库、缓存、服务器推送、消息队列、日志与对象存储可以按实际需求选择。支持持久化、GraphQL、投递、进程、文件操作和本地发布制品。

- [能力登记](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/pack.json)
- [工程接线](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/SKILL.md)
- [本机开发二进制](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-build-local/SKILL.md) 由 Harness 的 `build --local go-server.local-build` 构建并归档。
- [构建与交付](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-configure-release/SKILL.md)

项目如需为调用方准备 Logo 或图标资源，使用 [Harness 的 ui.identity](https://github.com/BFTools3666/bifang-harness/blob/main/.agents/skills/bifang-ui-identity/SKILL.md)。

本包源自 [Web / Extension Harness 模板](https://github.com/BFTools3666/bifang-web-extension-harness-template/tree/ba9f7d1be6b33c6f6b80e172f24cd6b3ae8114c1)。

## 在 Harness 中使用

在 [bifang-harness](https://github.com/BFTools3666/bifang-harness) 检出目录执行。

```sh
node scripts/harness.mjs packs sync --pack go-server
# 使用返回的 cache 路径作为 --cache-dir（查看全量地图时运行 packs sync）
node scripts/harness.mjs discover --pack go-server --cache-dir "$pack_cache"
node scripts/harness.mjs load --select go-server.adapter --cache-dir "$pack_cache"
```
