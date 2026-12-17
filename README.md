# FSCM 供应链助手

在 Windows 版 Codex 中用中文查库存、做采购分析、检查 SKU 和维护产品。已有 FSCM 连接可直接复用。

## 复制这段给本机 AI

```text
帮我安装 https://github.com/freeb-vip/chatgpt-plugin 里的 FSCM 插件，复用已有连接，只查询工作空间和授权状态。如果还没连接，请给我一键连接入口。
```

第一次使用时，按下面两步完成授权。已连接的用户跳过第一步。

1. 登录 [FSCM → 连接本机 GPT](https://fscm.freeb.vip/user-center?tab=api-tokens&connect=codex)，核对工作空间，按页面提示下载并安装 **Windows 连接工具**。回到页面点 **一键连接**，允许打开 FSCM GPT，看到「连接已验证」。
2. 完全退出并重开 Codex，在新对话中发送下面这句。

> 连接 FSCM，告诉我当前工作空间、授权到期时间和可用功能。只查询。

这段安装指令适用于能操作本机且有 Codex CLI 和 Git 的 AI。**只想直接查询**时，单独完成网页连接即可，插件会补充任务指引和示例。插件安装不会自动授予业务权限。网页版对话无法直接使用 Windows 本机保存的连接。

## 可以直接问

| 要做什么 | 复制给 AI |
| --- | --- |
| 查缺项 | 检查 FSCM 产品 B72 有哪些 SKU，列出编码、颜色、尺寸、缺图和缺少的泰语资料。只查不改。 |
| 找滞销品 | 按当前有权限的仓库查 FSCM 库存金额最高的 30 个产品，标出近 60 天没有销量的产品。说明币种和统计日期。 |
| 算补货量 | 用 FSCM 最近 30 天销量、可用库存和在途量估算未来 15 天的补货需求，列明计算依据，先不要下单。 |
| 准备建档 | 根据附件预检 FSCM 产品 B72，按真实规格给出 SKU 编码与图片匹配表。如有重码先列出来，不提交。 |
| 准备调价 | 在 FSCM 找出低于建议价的商品，汇总调价预览，等我确认后再执行。 |

## 授权和断开

- 个人中心的通用连接继承当前用户在该工作空间的业务权限，可能包括写入。只处理少量产品时，可从「产品中心 → 勾选产品 → MCP 操作」连接。新品提案从「新品上架」连接。
- Windows 连接默认 24 小时，可在网页选择 30 天或 6 个月。授权到期后重新连接。用同一 Windows 用户打开 Codex。
- 客户端可能要求确认工具调用。高影响操作先展示清单，确认仅适用于该清单，原有业务审批仍生效。
- 如需停用，到 [连接页面](https://fscm.freeb.vip/user-center?tab=api-tokens&connect=codex) 断开并核对凭据已吊销。仅卸载插件不会吊销授权。
- 若插件已安装却找不到工具，先在连接页面检查状态，确认 Codex 彻底重启。已有有效连接时不要重复添加同一 MCP 服务。不要把 Token、配置或截图中的密钥发到对话里。

## 其他安装方式

<details>
<summary>手动安装或更新 Codex 插件</summary>

在带有 `codex plugin add` 命令的客户端运行。安装前先用 `codex plugin marketplace list` 检查来源，已有指向本仓库的 `freeb` 时跳过添加市场，来源不同请勿覆盖。已启用插件时复用即可。

```powershell
codex plugin marketplace add https://github.com/freeb-vip/chatgpt-plugin.git
codex plugin add fscm@freeb
codex plugin list --marketplace freeb
```

更新来源用 `codex plugin marketplace upgrade freeb`。卸载插件用 `codex plugin remove fscm@freeb`。若版本不支持命令安装，可在支持仓库来源的桌面插件目录中选择 **Freeb · FSCM → FSCM** 安装。

</details>

<details>
<summary>个人远程插件包，适用于支持 OpenAI Bearer 密钥配置的客户端</summary>

[下载个人插件 ZIP](https://github.com/freeb-vip/chatgpt-plugin/raw/refs/heads/main/packages/fscm.zip)。已经通过 Windows 连接的用户无需安装此包。

1. 仅在支持**个人私有插件导入和独立密钥输入**的客户端导入 ZIP，核对服务为 `https://fscm.freeb.vip/api/mcp`。没有个人密钥输入框、只支持 OAuth 或要求共用凭据时，请停止，改用上面的 Windows 方式。
2. 从 [个人中心 → API Token](https://fscm.freeb.vip/user-center?tab=api-tokens) 选择工作空间，在「复制 MCP」下拉菜单选择「复制标准 MCP 配置」。仅在本机安全查看，取 `Authorization` 中 `Bearer ` 后面的值，填入客户端专用密钥框。不要上传完整配置。此方式默认授权 24 小时，最长 7 天。
3. 发出上面的连接检查指令。FSCM 从 MCP 凭据确定工作空间，无需手填工作空间 ID。授权过期后到原页面重新签发并替换。

此包采用 [OpenAI 的个人密钥声明](https://developers.openai.com/plugins/build/plugins#fixed-bearer-tokens-and-api-keys)，未包含任何访问凭据。只接受基础 Agent Plugins MCP Schema 的校验器可能拒绝 `extensions.com.openai`。当前通过 GitHub 分发，未上架 ChatGPT 公共目录。

</details>

## 源码与验证

- [Windows 连接工具 1.3.0 与构建说明](windows/) 负责本机配对、Windows 加密存储与 Codex 配置。
- [桌面插件 1.0.0](plugins/fscm/) 通过 [仓库市场](.agents/plugins/marketplace.json) 安装，包含 [FSCM 技能](plugins/fscm/skills/fscm/SKILL.md)，复用现有连接。
- [远程配置](packaging/remote/mcp.json) 仅加入个人 ZIP。用 Python 3.9+ 运行 `python packaging/build.py` 重新打包，`python packaging/build.py --check` 校验提交的 ZIP 与源码一致。
- 开发时可在仓库根目录用 `codex plugin marketplace add .` 加载本地来源。打包或修改技能后，先检查未连接时给出的引导，再用已授权账号在新会话运行只读检查。不要提交本地配置、密钥或业务数据。
- 图标沿用 [FSCM 原始图标](https://github.com/freeb-vip/fscm/blob/2a7b2a8f4a444a2217f45102b1b4cdbaafa8a8e3/frontend/public/default-logo.svg) 并调整显示尺寸，见 [原许可](plugins/fscm/assets/LICENSE)。
