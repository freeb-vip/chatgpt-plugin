# 预览与提交

1. 检查用户请求、当前工作空间、对象、权限和数据版本。每笔独立写入使用不同的 UUID 作为 `request_id`，同一请求重试保留原值。普通资料编辑按工具契约执行。遇到 `confirmation_required` 时停止写入，改走预览。
2. 高影响操作用 `api_preview`，独立操作分批用 `api_preview_batch`，每批 1 至 20 项。专用工具按服务要求用 `tool.工具名` 作为 `operation_id`，原参数放入 `body`，内外 `request_id` 一致。没有通用工具时只按开放的专用流程操作，不绕过审核。
3. 按 `index` 对应原请求，只将有 `preview_id` 的条目列入待确认清单。合并展示全部批次的目标、数量、前后差异、风险、失败项和最早截止时间。等待用户对清单明确确认一次。只要求预览时在这里结束。
4. 单项用 `api_confirm` 原样附 `preview_id` 与 `confirmed=true`。多项用 `api_batch`，顶层传 `confirmed=true`，`items` 只含已确认的原参数、原 `request_id` 与对应 `preview_id`，每批至多 20 项。不要混入未经预览的写入。目标、参数或版本变化、预览过期时，对受影响项重新预览并确认。
5. 超时或重连后先用 `api_task_get`、`api_history` 或对应业务任务工具核对结果，再恢复未完成项。回读成功项，用 `api_verify` 或详情校验实际值。区分已提交、审核中和已生效，不因某项失败重复提交整批。
