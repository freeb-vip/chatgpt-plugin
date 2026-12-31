# FSCM 供应链助手 2.5.0

在支持插件和 MCP OAuth 的客户端里查库存、做采购分析、检查 SKU 和维护产品。插件自带 FSCM 连接，首次使用在浏览器登录并选择工作空间。安装指令不含密钥。

工具列表显示不全时，插件会通过同一连接查找并调用有权限的专用工具。可直接问「查一下 FSCM 新品上架是否开启审核、选品理由是否必填」或「只读检查 FSCM 的 X50 各 SKU 主图、语言配图和最近换图记录」。无需重新授权。

## ChatGPT Work 首次连接

1. 在当前 ChatGPT 账号和工作空间打开 [插件](https://chatgpt.com/plugins)，优先使用已经配置好的 FSCM 私有插件。只有 Codex 本地插件或 SKILL.md 时，使用完整的 [FSCM 插件包](packages/fscm.zip) 导入私有插件。管理员限制安装时，请管理员为当前工作空间启用。
2. 如果客户端仅支持添加自定义 MCP 服务器，选「＋ → Add custom MCP server」，名称填 FSCM，使用 `https://fscm.freeb.vip/api/mcp` 和 OAuth 动态客户端注册（DCR）。无需填写密钥。已有可用连接时不要再创建。
3. 在 ChatGPT 内点击连接，通过 FSCM 确认账号、工作空间和期限，等待工具扫描完成。Codex 本地登录与 ChatGPT 云端连接分别管理。不要把本地令牌复制到 Work。
4. 新建对话，发送「用 FSCM 查询当前工作空间、授权期限，并查一条 SKU，只读」。核对实际工具调用记录和返回值。若工具未加载，检查账号、工作空间、插件启用状态、连接以及管理员的工具策略，更新工具目录后再试。
5. 检查发布时先要求「只预览，不执行」。检查范围和价格后由用户确认。禁止用正式发布来测试连接。

## 从已有商品搬家

在 FSCM「产品发布 → 产品列表」的商品卡片或表格行点击「复制 AI 提示词」。从 FSCM 店铺管理中选择同一账号下的其他授权店铺（一次最多 20 家），核对减免比例，粘贴到已连接 FSCM 的 AI 对话中。也可说「把来源店 A 的商品 0007 搬到 B、C 两店，先预览」。同店有多条同码链接时，指定平台商品 ID 或从列表复制。

插件先查 `publication_move_guide` 获取限制与图片上传步骤，再用 `publication_move_preview` 核对来源、目标、SKU 定价、库存和主图素材。「快速发布」确认后系统逐店生成标题和主图。「先看标题和主图」由 AI 逐店准备标题与素材供核对。确认后发布新链接并核验折扣。原链接保留。需要支持该工具的 FSCM 服务端与发布权限，更新插件本身不会修改店铺。

## 采购和账单示例

- 查询 FSCM 各授权仓库 X78 的现货、可用库存和在途，注明数据时间。
- 根据最近 30 天销量和现货制作 45 天补货方案，按整箱列出建议采购量和金额。只试算，不建单。
- 查看采购单对应的厂家订单，列出未下单、未确认、发唛失效和生产延期的项目。
- 把集运账单按已付、待付和币种汇总，与同柜厂家货款分开列示，只查不改。

新工具按服务器当前版本和角色开放，详见[采购和账单](plugins/fscm/skills/fscm/references/supply.md)。

## 直接发送给 AI 的店铺任务

- 在 FSCM 查虾皮 17 店的 X78，列出在售链接、每个 SKU 的标价、折后价和运营建议价，只查不改。
- 把虾皮 17 店 X78 的第 2 张图移到首位，优化泰语标题，用附件替换白色 SKU 图，白色折后价改成 37 泰铢。先给我看差异，不提交。
- 虾皮 17 店 X78 的全部在售 SKU 按运营建议价调价，保留原标价，先预览。
- 从指定来源店复制 X50 到虾皮 17 店，按运营建议价、减免 80% 预检新链接和首发库存，等我确认。

在线修改和新链接发布均先确认目标店与链接，提交后核验实际结果。新版字段以当前服务器返回的工具契约为准。

## 从 FSCM 页面开始

进入「个人中心 → 访问凭据」，选择 Codex 或 WorkBuddy，点击「复制安装指令」，发送到对应客户端。已有有效授权可以继续用。首次登录时请本人核对账号、工作空间和有效期，点击「允许并连接」。复制不会授权、安装或提交业务修改。若 AI 没有安装权限，请按客户端提示操作。

在「产品中心」可先勾选产品，再点击「复制插件任务」并发给已连接的客户端，附上具体要求。勾选限定本次任务目标，插件权限以工作空间授权为准。新建产品前取消勾选。在「新品上架」复制的任务只走预检与审核。两个入口都可在下拉菜单查看示例。

## 在 WorkBuddy 中安装

1. 从 FSCM 访问凭据的 WorkBuddy 安装帮助下载 [本地市场 ZIP](packages/fscm-workbuddy.zip)，对照同一页面的 SHA-256 校验原始 ZIP，通过后完整解压并保留隐藏目录。此校验值不适用于 GitHub 源码 ZIP 或在线市场。
2. 在「插件 → ＋ → 添加插件市场」选择包含 `.codebuddy-plugin/marketplace.json` 的解压根目录。安装并启用 freeb 中的 FSCM。仅支持 Git 地址的版本可在包含该清单的版本发布后添加本仓库。
3. 连接插件中的 FSCM 服务，完成网页授权后新建对话，发送「请查询 FSCM 当前工作空间、环境和授权到期时间，只查不改」。如果该版本没有兼容的 OAuth 登录入口，先更新客户端，不要把密钥粘贴进聊天。安装成功和完成授权需分别核对。

参考 [WorkBuddy 插件说明](https://www.codebuddy.cn/docs/workbuddy/Plugins) 和 [腾讯插件市场规范](https://www.codebuddy.cn/docs/cli/plugin-marketplaces)。

## 在日常 Codex 中连接一次

把下面这句话发给平时登录 ChatGPT 的 Codex。安装和登录都在同一个 Windows 账号、同一个 Codex 配置中完成。

> 请从 https://github.com/freeb-vip/chatgpt-plugin 安装或升级 FSCM 插件到当前登录的 Codex。使用仓库的 scripts/connect_codex.py，沿用当前 CODEX_HOME。如检测到冲突，先告诉我，不要覆盖已有配置。引导我在 FSCM 网页核对工作空间和授权时间。不要复制密钥。

1. 在 FSCM 官方登录页核对账号、回调对象和工作空间。仅允许自己刚刚发起的连接。本机客户端的回调指向本机。授权默认 24 小时，最长 7 天，测试可选 10 分钟。
2. 点 **允许并连接**。回到原客户端，若插件刚安装，请重启 Codex。打开新对话，直接问下面的问题。无需选择插件、复制授权码或指定工具。
3. 如果已有授权，安装工具会复用 Codex 的登录状态。授权到期后需再次登录。不要把测试配置里的登录文件复制到日常配置。

> 帮我查 FSCM 生产环境当前工作空间、系统版本、授权到期时间、业务模块总数和可用数。只查不改。

> 请在 FSCM 生产环境取 SKU 列表第一页的第一条，确认有没有编码和关联产品编号，不显示编号。只查不改。

每次连接只授权一个工作空间，账号可能拥有写入权限。授权过期后需重新连接。可在 [FSCM 个人中心 → 访问凭据](https://fscm.freeb.vip/user-center?tab=api-tokens) 找到 **FSCM Plugin · OAuth** 并吊销。卸载插件不会自动吊销服务端凭据。

## 可以直接问


| 要做什么 | 复制给 AI |
| --- | --- |
| 查缺项 | 检查 FSCM 产品 B72 有哪些 SKU，列出编码、颜色、尺寸、缺图和缺少的泰语资料。只查不改。 |
| 找滞销品 | 按当前有权限的仓库查 FSCM 库存金额最高的 30 个产品，标出近 60 天没有销量的产品。说明币种和统计日期。 |
| 算补货量 | 用 FSCM 最近 30 天销量、可用库存和在途量估算未来 15 天的补货需求，列明计算依据，先不要下单。 |
| 准备建档 | 根据附件预检 FSCM 产品 B72，按真实规格给出 SKU 编码与图片匹配表。如有重码先列出来，不提交。 |
| 准备调价 | 在 FSCM 找出低于建议价的商品，汇总调价预览，等我确认后再执行。 |

## 安装工具与升级

从本仓库根目录执行以下命令。需要 Python 3.11+、Git 和支持 `codex plugin` 的 Codex CLI。不要设置新的 `CODEX_HOME`。使用自定义目录时，先核对安装程序输出的路径与日常客户端一致。

```powershell
python scripts/connect_codex.py --update --switch-from-legacy
```

程序核对 ChatGPT 登录状态和官方 GitHub 来源，通过 Codex 命令安装 `fscm@freeb`，检查 `fscm-oauth`，需要时使用 `codex mcp login` 在浏览器授权。`--update` 更新已注册的官方市场。省略该参数时复用已启用的插件。`--switch-from-legacy` 只在 Codex 取得 OAuth 登录状态后，给识别出的受管 Windows 连接添加一行 `enabled = false # FSCM plugin OAuth`，不会删除凭据或修改审批规则。自定义连接冲突时程序会停止。回退时先在插件设置中停用 FSCM，再从旧配置块移除上述一行并重启客户端。旧连接的凭据须仍在有效期内。

- `python scripts/connect_codex.py --install-only` 仅安装。若要在客户端内操作，请在同一配置中选择 **fscm-oauth → 登录**。登录后可重新执行带 `--switch-from-legacy` 的安装命令。
- `python scripts/connect_codex.py --check` 只检查注册和登录状态，不会登录或发起业务调用。实际有效期和工作空间以首次在线查询为准。
- 也可在同一配置中依次执行 `codex plugin marketplace add https://github.com/freeb-vip/chatgpt-plugin.git`、`codex plugin add fscm@freeb` 和 `codex mcp login fscm-oauth`。如果已注册同名市场先核对来源，已登录时跳过登录。
- 原生验收时新开两个对话，分别使用上面的中文问题。检查工具归属为 `fscm@freeb` 的 `fscm-oauth`、两次都没有登录提示、查询结果来自真实系统。禁止把手工指定工具、注入工具或旧版连接的结果作为自动加载成功的证据。

[下载 OpenAI 插件 ZIP](https://github.com/freeb-vip/chatgpt-plugin/raw/refs/heads/main/packages/fscm.zip) 仅适用于开放私有插件导入和 OAuth 动态客户端注册的客户端。此仓库通过 GitHub 分发，尚未提交到公共插件目录。不同版本的 ChatGPT 可能没有导入入口。

## 客户端只显示部分工具时

从 FSCM 服务 1.1.232 起，插件优先调用 `system_context`，若客户端仅加载部分工具，自动使用同一授权下的 `api_context` 或读取 `api_modules`、`catalog_context` 内的授权摘要。匹配工作空间和环境后直接完成查询。授权有效期以服务端返回为准。若工作空间不符、授权过期或无法确认指定环境，插件会停止对应操作。升级保留已有连接，无需复制凭据。

## 常见问题

- **安装后没有工具**。检查插件版本与启用状态，确认 `fscm-oauth` 已登录。若正在使用旧会话，重新打开客户端并新建对话。
- **登录后没有回到原客户端**。保持发起连接的客户端运行，在同一台设备上完成登录。请求超过 10 分钟或回调失败时，从插件重新发起。不要分享授权页面地址、回调链接或验证码。
- **权限不足**。先核对 `system_context` 返回的工作空间和凭据期限。授权继承账号的实时业务权限，正式发布、调价、库存调整、审批和删除等仍需先预览确认。

## 开发与验证

- [仓库市场](.agents/plugins/marketplace.json) 加载 [插件清单](plugins/fscm/plugin.json)、[MCP 服务](plugins/fscm/mcp.json) 和 [业务技能](plugins/fscm/skills/fscm/SKILL.md)。Codex 通过 MCP 的 401 挑战发现受保护资源和授权服务器。
- [OpenAI 配置](packaging/remote/mcp.json) 用于 ZIP，显式声明授权端点、DCR、资源和授权范围。两个包均不含客户端密钥、登录凭据或本地执行脚本。参考 [OpenAI 插件打包规范](https://developers.openai.com/plugins/build/plugins)。
- 使用 Python 3.9+ 执行 `python packaging/build.py` 和 `python packaging/build.py --check`，检查包与源文件一致。使用 `--web /path/to/fscm/frontend` 同步或校验网页下载包。FSCM 网页构建会读取两份 ZIP 的版本，自动生成下载地址和 SHA-256，无需手填哈希。
- 运行 `python -m unittest discover -s tests -v` 验证安装、迁移、冲突和授权复用，并核对生产服务的未登录挑战、资源、发行方和 OAuth 端点。该检查不签发凭据。授权后在新对话中按上面的只读提示词核对 `system_context` 和 `api_modules`，确认工具来源为 `fscm@freeb`。
- 图标源自 [FSCM 原始图标](https://github.com/freeb-vip/fscm/blob/2a7b2a8f4a444a2217f45102b1b4cdbaafa8a8e3/frontend/public/default-logo.svg)，见 [原许可](plugins/fscm/assets/LICENSE)。
