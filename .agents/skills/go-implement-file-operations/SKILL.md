---
name: go-implement-file-operations
description: 在 Go 服务真正需要读写本地文件或导入导出时实现路径、流式处理、原子写与资源归属，不创建假文件接口或扩张目录授权。
---

# 实施 Go 文件操作

并发写入、覆盖或恢复见[文件提交与恢复](references/file-recovery.md)。

读取当前实际允许根和用户操作；使用 filepath.Abs/Rel、Lstat 与真实路径检查限制越界和符号链接。服务接收文件标识而非任意宿主绝对路径；校验大小、类型与内容，流式处理，临时文件归当前请求并清理。覆盖同名冲突、取消、磁盘失败和越界，写成功后刷新只重读；返回真实可读结果。产品数据不写源码或模板资产目录。标准库足够时不加依赖，返回调用方。

本地上传用 `os.MkdirAll` 创建已授权的暂存或落盘父目录，使用项目约定的权限，再通过现有入口创建临时文件和提交。 [上传文件的存储目录](https://github.com/BFTools3666/bifang-harness/blob/main/WORKFLOWS.md#上传文件的存储目录)
