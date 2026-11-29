---
name: go-implement-verification
description: 为选定的 Go 邮箱注册操作接入验证码、受控开发模拟或真实投递，复用服务端校验和单次消费资产。
---

# Web Harness：实施验证码与投递

消费已确认的用户域范围、真实服务归属和[身份生成合同](https://github.com/BFTools3666/bifang-web-extension-harness-template/blob/ba9f7d1be6b33c6f6b80e172f24cd6b3ae8114c1/.agents/skills/web-compose-capabilities/knowledge/identity.md#邮箱注册与验证码的生成合同)，完成后返回调用方。自建邮箱注册默认启用验证码；未配置邮件服务时开发环境默认模拟投递，不再询问。基础登录、找回和短信分别判定；已有外部服务遵循可信合同。

## 实施与配置

确认 Go 成员实际采用的注册和持久化契约。按 [账号参考资产](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-service/assets/go-service-user-api/README.md) 及本 Skill 的 `assets/` 选择所需 Go 实现和测试，按成员模块名与真实 handler、service、repository 和配置逐项接入。已有投递或持久化路径继续以当前成员为准。

- 实施自建邮箱注册时同时接入验证码及相应状态、表和发码路由。主配置使用 enabled=true、mock=false；选用开发模拟时只在开发配置启用 mock=true。
- 明确选择验证时安装目标锁、预留状态、验证码模型和真实发码路由，配置 enabled=true。SMTP overlay 使用标准库、STARTTLS/隐式 TLS、超时和可取消连接；服务端配置 provider=smtp、smtp.host/port/from、tls_mode、timeout，账号密码必须同时有或同时无。秘密只在服务端，配置不完整明确报错。
- 未接真实邮件服务时默认只在 dev 使用模拟投递。发送成功后直接在当前表单显示实际验证码及“暂未接通邮件发送”，用户手动输入；到期、更换邮箱、注册成功或卸载后清除。只模拟邮件投递，账号、仓储、用途、限额及单次消费均由真实服务完成，不生成业务 Mock。test/staging/prod 拒绝 Mock，找回拒绝 Mock；交付如实报告未发送真实邮件。配置真实 SMTP 时同时设置 mock=false；真实回执不含 code，页面自动移除回显。
- 非开发环境或真实投递模式缺少 provider/SMTP 配置时明确报错，不回退模拟或固定码。已有服务按可信合同消费；短信或找回需真实通道，不能沿用注册模拟。

## 生命周期与响应

crypto/rand 生成并哈希持久化。规范化 target/type/scene 后首先事务锁定目标，检查重发和每日限额并预留 Delivering 记录及 latest 指针；新邮箱无账号时也必须串行。事务外单次发送，再次锁定并核对 latest 后作废旧码、激活新码。失败或未知保留额度事实，不自动重发，迟到发送不得激活旧预留。绝不向日志、URL 或前端持久存储写明文验证码。

注册发码回执明确 expires_at（Unix 秒）、expires_in/重发间隔（秒）、code_length 和 mock；真实响应必须省略 code。UI 用统一匿名 typed adapter，核对场景、期限、码长及开发边界。注册装配的发码入口规范 scene 后只允许 register，其他用途明确拒绝。独立接线找回时采用 [找回发码辅助](https://github.com/BFTools3666/bifang-skills-for-go-server/blob/main/.agents/skills/go-implement-verification/assets/password-reset/internal/api/v1/password_reset.go.txt)，对合法已存在/不存在邮箱使用相同防枚举反馈；先解析规范 scene 再分派，不能通过大小写或空格绕过。

校验与消费分离；消费在账号/组织/owner 或改密的同一事务里，条件同时复核状态、期限和尝试次数。任何资源写入失败都回滚消费。注册成功后由唯一会话显式登录；只重试登录或查询未知结果，不自动重放注册。

## 验证

生成工程使用隔离 SQLite，覆盖成功、缺码/错码/过期/用途/尝试上限、重发作废、同一新邮箱并发限额、并发单次消费和 owner 写入失败回滚；非 dev Mock 拒绝，SMTP 使用本机协议测试。真实通道交付还需经授权收件方证明实际接收与一次消费；开发 Mock 只报告模拟投递，不声称真实邮件已发出。前端覆盖更换邮箱、A→B→A 迟到、取消/卸载、重发倒计时恢复及注册已成功只重试登录。
