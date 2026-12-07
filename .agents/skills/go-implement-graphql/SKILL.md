---
name: go-implement-graphql
description: 仅为列表查询或其他带业务查询条件的 GET 类读取实现 Go GraphQL SDL、resolver 和前端 typed Query，其余请求使用 RESTful，复用领域 service。
---

# 实施 Go 查询契约

按 [数据访问规范](https://github.com/BFTools3666/bifang-skills-for-react/blob/main/.agents/skills/web-review-api-contract/references/data-access.md) 的 REST 与 GraphQL 分工，仅列表查询或其他带业务查询条件的 GET 类读取必须使用 GraphQL，返回单对象、数量或布尔值也适用；其余请求全部 RESTful，路径 ID 和作用域仅定位资源时不算业务查询条件。只为已选查询创建 SDL：按真实返回形状明确条件、字段与授权；分页集合再明确过滤、排序，并按 [分页类型](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-graphql/internal/graphql/pagination.graphqls) 二选一：可跳页列表用 1-based page/pageSize 返回 items + pageInfo: OffsetPageInfo，无限滚动或持续写入的列表用 Relay first/after 返回 edges/pageInfo: PageInfo/totalCount；不给单对象或标量强加分页。health/me 是锁定来源的引导样例，最终公开 SDL 必须移除这些无条件根字段；不能仅因读取复杂或聚合而改走 GraphQL。已有服务使用其真实 Schema；自建服务复用领域 service/repository，resolver 不复制业务规则。

按真实查询契约区分公开与受限 resolver：公开查询允许匿名成功，只返回已批准的公开字段，不为 GraphQL 自动新增账号表、用户 service、Token 或验证码依赖；受限查询才消费既有认证与组织/权限上下文，在 service/repository 内校验作用域，匿名或越权不泄漏条目/total。混合端点允许解析可选身份，各字段仍按自身契约授权，不能在传输层统一拒绝匿名。

[参考资产](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-graphql/README.md) 是锁定的账号查询引导。新项目使用 Go 1.27 和 gqlgen v0.17.98，依据所选查询重新生成。

- 已有 GraphQL 模块按当前 SDL、resolver 和领域 service 增量修改。首次公开查询使用当前领域的最小 SDL、gqlgen.yml 和 resolver；在执行引擎生成前不挂载依赖它的 HTTP 模块。用 `go get -tool github.com/99designs/gqlgen@v0.17.98` 声明生成器，运行 `go tool gqlgen generate`，成功后执行 `go mod tidy`。
- 首次复用账号引导资产时，先具备所选 resolver 实际消费的用户 service/token 依赖。替换 project_id，把 generated/internal/graphql/generated.go 引导快照恢复到目标 internal/graphql/generated.go，并保留 model/models_gen.go。完整引导树恢复后，声明本次生成器版本，按实际 SDL 运行 gqlgen generate，再运行 go mod tidy。团队增量适配使用本包的[团队基线](https://github.com/BFTools3666/bifang-skills-for-go-server/tree/main/.agents/skills/go-implement-service/assets/team-baseline)。

最终 SDL 仅定义已选列表/条件 GET 类读取，删除来源 health/me，并将 Playground 示例改为真实操作。按目标 SDL 重新生成后，仅当 deps.Config.GraphQL.Enabled 时装配当前领域 HTTP 模块；同步配置 graphql.enabled、真实 endpoint 及该成员 go.mod/go.sum，不把缺生成文件当成已交付。

标准 GraphQL {data,errors} 与 REST 的裸资源 / Problem Details 分开解析，错误的 extensions 携带同一套 code 与 request_id；Query 缓存继续归前端 TanStack Query。拒绝无限 pageSize 与无界树。无条件读取、路径 ID 详情与全部写操作沿 RESTful 合同，不新增 Mutation 或 Subscription。通过 `$go-test-service` 覆盖本次查询的真实 HTTP 成功、空页和非法变量；公开查询验证匿名成功及字段边界，受限查询验证匿名拒绝与跨组织拒绝，再返回调用方并携带已有证据。

## 避免 N+1 查询

列表中每一项再解析关联字段（如成员的组织、团队的创建者）时，逐条查库会让一次查询放大成 1+N 次。按下列方式处理：

1. 列表本身由 repository 一次分页读取，并在同一查询里用 `Preload` 或 `JOIN` 带出一对一的必需关联；不在列表 resolver 的循环里调用单条 service。
2. 跨项解析的关联字段使用 [gqlgen 推荐的 dataloader](https://gqlgen.com/reference/dataloaders/)：`go get github.com/vikstrous/dataloadgen`，在 repository 增加 `ListByIDs(ctx, ids []model.ID)`（`WHERE id IN ?`，同样带组织作用域过滤），由 loader 的批量函数调用。结果按传入 ID 顺序返回，缺失项返回 `nil` 加对应错误，不能错位。
3. loader 按请求创建：在 GraphQL 路由组的 gin 中间件中构造 `Loaders` 并写入 `context`，resolver 用 `loaders.For(ctx).User.Load(ctx, id)` 读取。禁止全局或跨请求共享 loader，否则会把一个用户的缓存结果泄漏给另一个用户。
4. 字段 resolver 只在 SDL 真正暴露该关联时添加（`gqlgen.yml` 的 `resolver: true`），没有关联字段就不引入 dataloader。
5. 服务已设置 `extension.FixedComplexityLimit(256)`，再配合 `pageSize` 上限 100 拦截深层嵌套。测试用 SQL 计数或 GORM 日志断言一页 N 条数据的查询次数是常数。
