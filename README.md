# FSCM 供应链助手 2.0

在支持插件和 MCP OAuth 的客户端里查库存、做采购分析、检查 SKU 和维护产品。插件自带 FSCM 连接，首次使用在浏览器登录并选择工作空间。无需 Windows 连接工具，也无需复制 Token。

## 把这句话发给本机 Codex

```text
请从 https://github.com/freeb-vip/chatgpt-plugin 安装或更新 FSCM 插件 fscm@freeb 到 2.0。连接插件自带的 fscm-oauth，提示我在 FSCM 网页登录授权。完成后只读检查当前工作空间、授权到期时间和可用业务模块。
```

1. 在支持安装插件的客户端中启用 **FSCM**。如果客户端没有自动打开浏览器，在插件或 MCP 连接设置中选择 **fscm-oauth → 登录**。
2. 在 `https://fscm.freeb.vip` 登录，核对账号、授权对象和工作空间。**只有自己刚刚发起的连接才允许**。本机 Codex 将返回本机回环地址，ChatGPT 使用官方回调。授权有效期默认 24 小时，最长 7 天。
3. 点 **允许并连接**，回到原客户端并新建对话。已有 Windows 连接时，可用下面这句明确指定插件。

> 只用 FSCM 插件的 fscm-oauth 调用 system_context，告诉我当前工作空间名称、编号、权限和授权到期时间。不要使用本机旧连接，不修改数据。

每次连接只授权一个工作空间，账号可能拥有写入权限。授权过期后需重新连接。可在 [FSCM 个人中心 → API Token](https://fscm.freeb.vip/user-center?tab=api-tokens) 找到 **FSCM Plugin · OAuth** 并吊销。卸载插件不会自动吊销服务端凭据。

## 可以直接问


| 要做什么 | 复制给 AI |
| --- | --- |
| 查缺项 | 检查 FSCM 产品 B72 有哪些 SKU，列出编码、颜色、尺寸、缺图和缺少的泰语资料。只查不改。 |
| 找滞销品 | 按当前有权限的仓库查 FSCM 库存金额最高的 30 个产品，标出近 60 天没有销量的产品。说明币种和统计日期。 |
| 算补货量 | 用 FSCM 最近 30 天销量、可用库存和在途量估算未来 15 天的补货需求，列明计算依据，先不要下单。 |
| 准备建档 | 根据附件预检 FSCM 产品 B72，按真实规格给出 SKU 编码与图片匹配表。如有重码先列出来，不提交。 |
| 准备调价 | 在 FSCM 找出低于建议价的商品，汇总调价预览，等我确认后再执行。 |

## 手动安装与升级

安装前运行 `codex plugin marketplace list`。如果已有同名来源，先核对地址，避免覆盖其他仓库。首次安装可执行以下命令。

```powershell
codex plugin marketplace add https://github.com/freeb-vip/chatgpt-plugin.git
codex plugin add fscm@freeb
codex plugin list --marketplace freeb
```

已安装 1.0 的用户可先执行 `codex plugin marketplace upgrade freeb`，随后检查插件版本并在客户端更新或重装插件。完全退出再重开客户端。原 Windows 工具注册的 `fscm` 保持独立，OAuth 不会读取或继承该授权。

[下载 OpenAI 插件 ZIP](https://github.com/freeb-vip/chatgpt-plugin/raw/refs/heads/main/packages/fscm.zip) 仅适用于开放私有插件导入和 OAuth 动态客户端注册的客户端。此仓库通过 GitHub 分发，尚未提交到公共插件目录。不同版本的 ChatGPT 可能没有导入入口。

## 常见问题

- **安装后没有工具**。检查插件版本与启用状态，确认 `fscm-oauth` 已登录。若正在使用旧会话，重新打开客户端并新建对话。网页提示 Windows 工具连接成功只能说明旧连接状态。
- **登录后没有回到原客户端**。保持发起连接的客户端运行，在同一台设备上完成登录。请求超过 10 分钟或回调失败时，从插件重新发起。不要分享授权页面地址、回调链接或验证码。
- **权限不足**。先核对 `system_context` 返回的工作空间和凭据期限。授权继承账号的实时业务权限，正式发布、调价、库存调整、审批和删除等仍需先预览确认。
- **只使用 Windows 连接工具**。可继续使用 [原连接页面](https://fscm.freeb.vip/user-center?tab=api-tokens&connect=codex) 和 [1.3.0 工具源码](windows/)。两种连接的有效期分别管理。

## 开发与验证

- [仓库市场](.agents/plugins/marketplace.json) 加载 [插件清单](plugins/fscm/plugin.json)、[MCP 服务](plugins/fscm/mcp.json) 和 [业务技能](plugins/fscm/skills/fscm/SKILL.md)。Codex 通过 MCP 的 401 挑战发现受保护资源和授权服务器。
- [OpenAI 配置](packaging/remote/mcp.json) 用于 ZIP，显式声明授权端点、DCR、资源和授权范围。两个包均不含客户端密钥、登录凭据或本地执行脚本。参考 [OpenAI 插件打包规范](https://developers.openai.com/plugins/build/plugins)。
- 使用 Python 3.9+ 执行 `python packaging/build.py` 和 `python packaging/build.py --check`，检查包与源文件一致。
- 运行 `python tests/test_discovery.py` 核对生产服务的未登录挑战、资源、发行方和 OAuth 端点。该检查不签发凭据。授权后在新对话中按上面的只读提示词核对 `system_context` 和 `api_modules`，确认工具来源为 `fscm@freeb`。
- 图标源自 [FSCM 原始图标](https://github.com/freeb-vip/fscm/blob/2a7b2a8f4a444a2217f45102b1b4cdbaafa8a8e3/frontend/public/default-logo.svg)，见 [原许可](plugins/fscm/assets/LICENSE)。
