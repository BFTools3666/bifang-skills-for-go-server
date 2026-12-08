---
name: go-server-app-update
description: 在 Go 服务的现有认证、存储和部署入口实现应用更新、整包上传和 OTA 查询，并验证部署链路和公开信任材料。
---

# Go 应用更新服务

依据 [应用更新与整包升级 SOP](https://github.com/BFTools3666/bifang-harness/blob/main/WORKFLOWS.md#应用更新与整包升级) 使用项目的协议和实际客户端，再追到当前 Gin 路由、认证中间件、持久化层、服务配置加载与网关。使用现有授权与审计接线限定上传、发布、撤回和恢复，写入前验证目标渠道、平台、格式、版本、大小和服务端计算的摘要。将整个 multipart 请求的限制与单文件限制分开，按已有流式文件处理方式写到隔离的暂存位置，验证通过后才进入草稿存储。

无签名或无构建回执的整包可以按上述校验上传。记录实际签名状态，有回执时核对上传字节与回执的摘要、平台和版本，分别应用产品或分发平台在后续阶段明确规定的要求。已出现的签名要用实际发布证书或验证材料校验，清单签名与 OTA 信任各自核查。查询旧客户端时，用其显式可消费的更新类型决定响应。同一响应过滤它无法处理的整包与对应强更门槛，继续提供符合宿主范围和构建号的 OTA。

本地上传存储复用 Go 文件操作的目录创建和暂存入口，并验收首次有权限上传。 [Go 文件操作](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-file-operations/SKILL.md) · [上传文件的存储目录](https://github.com/BFTools3666/bifang-harness/blob/main/WORKFLOWS.md#上传文件的存储目录)

若服务读取公开验证文件，配置 [随包公开验证材料](https://github.com/BFTools3666/bifang-skills-for-release/blob/main/.agents/skills/bifang-release-workflow/references/public-verification.md)。以 `go-server.package` 从 Harness 构建，验收最终 ZIP 内的 Go 二进制、所选阶段的合并配置、公开材料路径和指纹，再随二进制解包部署。项目原始 `dist` 文件仍是打包输入，部署使用 Harness 返回的归档副本。

演练走实际授权路由和已分发代表性客户端，验证未签名整包与无回执上传、草稿隔离、发布、查询、下载、验签和撤回或恢复。使用目标网关实测请求与分发源，根据请求 ID、HTTP 状态和实际 Go 进程日志追踪网关请求体限制、Gin multipart、存储、校验或配置失败。分别记录无更新、服务故障、服务端下发、客户端暂存和设备激活结果。
