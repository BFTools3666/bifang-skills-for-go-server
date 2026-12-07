# Go 的 MongoDB 原生仓储

- 确认成员选择 MongoDB。通过 `Dependencies.Mongo` 取得启动时配置的 `*mongo.Database`，从 `internal/repository` 复用 Go Driver v2 的泛型仓储和服务端确定的集合名。模板 `Document[T]` 将字符串 `_id`、`organization_id`、`version` 与业务 `value` 分开，初始版本为 1。实际领域时间放在业务载荷，按约定写入同一次更新。 [MongoDB Go Driver API](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2@v2.10.1/mongo)
- scope 来自服务端已校验的组织身份。查询、列表和聚合在数据库中应用 `organization_id`，把调用方参数映射为明确允许的字段与操作。更新和删除同时匹配 `_id`、组织和正版本；更新原子递增版本。按模板合同将找不到、跨组织和版本冲突映射到相同的外部结果，避免泄露其他组织的记录。
- 仓储构造器不会建索引。按实际过滤与排序设计组织前缀的复合索引，用稳定的次排序字段处理分页平局。只有业务需要时设置组织内唯一约束，将组织字段纳入相应唯一键。模板的 `_id` 在集合内唯一。通过受控迁移建索引并核对既有重复数据、部署拓扑及目标查询执行计划。 [MongoDB 复合索引](https://www.mongodb.com/docs/manual/core/indexes/index-types/index-compound/)
- 单文档写入沿用原子更新。确实要跨多个文档或集合保持不变量时，由 service 在支持事务的副本集或分片集群用 Go Driver session 执行，将事务回调的 context 传给每个仓储操作。回调可能重试，外部投递等有副作用的操作放在可重试回调之外，并按实际合同保证幂等。用已授权的演练环境验证失败回滚和提交重试。 [Go Driver 事务](https://www.mongodb.com/docs/drivers/go/current/crud/transactions/) · [事务部署条件](https://www.mongodb.com/docs/manual/core/transactions-production-consideration/)
- 用隔离的实际 MongoDB 验证同组织 CRUD、其他组织不可见、旧版本并发写入冲突、适用的唯一索引和事务回滚。若业务走列表，再验证稳定分页和索引。记录部署拓扑、真实用例和恢复结果。
