---
name: go-implement-persistence
description: 为 Workspace Go 服务的实际业务实现 GORM 或 MongoDB 原生仓储、事务及已确认数据库迁移，处理唯一性、租户隔离、并发与失败恢复。
---

# 实施 Go 持久化

大数据量、批量查询和资源压力查[查询成本与一致性](references/query-efficiency.md)。

关系库查询与批量写入核对[参数类型与结果映射](references/bind-types.md)。

从服务成员的 `go.mod`、model/repository、数据生命周期和迁移合同开始。已选 MongoDB 时读 [MongoDB 原生仓储](references/mongodb.md)，按当前部署和生成模型实施。SQL 项目沿用选定的驱动及迁移入口。涉及受控迁移或生产切换时加载 [Go 数据库迁移](references/migration.md)。

service 拥有事务和领域不变量；repository 接收 context 与真实数据库，保持与 Gin 解耦。SQL 模型进入 AllModels 才能建表。ID 按字符串传输，时间单位显式，金额用整数最小单位。组织数据按已授权的组织隔离，成员主体单独校验。

在隔离的实际目标数据库验证唯一约束、并发版本、幂等键与事务回滚，覆盖事务失败、重复或冲突、跨组织拒绝及重启持久化。涉及既有数据时先明确迁移与恢复条件。返回调用方。
