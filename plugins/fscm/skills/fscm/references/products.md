# 产品与 SKU

先查 `catalog_context` 核对可操作范围。已有产品用 `catalog_search` 精确匹配编码，再通过 `catalog_get`、`catalog_check` 获取真实规格、SKU 和缺项。多个候选只对歧义项求证。

- **正式产品**。先查重，只有 `can_create_product` 允许时才新建。用 `catalog_code_rules` 查同类编码和后缀，明确基础码时传 `product_code`。只创建已确认的真实组合，各项使用唯一 `variant_key`，按规则确定 `sku_suffix`。保留中文及已有译文，按要求补泰语或英语，不能从示例猜测真实价格、库存或规格。
- **预检**。`catalog_preview` 直接传建档字段，核对返回的 `codes`、组合与图片，仅在返回 `rule` 时按契约回填。需要提交时 `catalog_commit` 携带预检的 `document`、`preview_hash` 和 `request_id`。用 `result.sku_ids` 对照各 `variant_key`，逐项 `catalog_verify`。
- **新品提案**。按可用的 `proposal_context` 或 `catalog_context` 查看审核要求。预检包含选品理由、主图和真实规格，提案不指定产品码或 SKU 后缀。仅在用户要求送审且满足确认条件时调用 `proposal_submit`，审核后以系统分配的编码为准。
- **换图**。先 `sku_image_get` 核对原图、颜色、规格及版本。未指定语言仅换 `main`。明确泰语或英语时只换 `localized` 对应的 `th-TH` 或 `en-US`，语言以实际契约为准。保留其他图片与未指定字段。用 `sku_image_generate` 和 `catalog_task_get` 查询生成结果，或使用用户素材及外部生成结果。
- **上传**。外部图片先 `catalog_upload_prepare`，只向服务返回的本站上传目标传输文件，仅使用该次临时上传凭据，成功后 `catalog_upload_complete`。同图复用按契约绑定对应条目。无法安全上传时说明阻塞，不伪造资源。按最新 SKU 时间和语言档案版本 `sku_image_apply`，回读验证，保留变更历史。冲突重新读取，禁止覆盖别人刚保存的修改。
- **跨店发布**。先 `publication_preview`，核对授权店铺、来源链接、折后价及阻断项。正式发布按 [预览与提交](changes.md) 确认后执行。用 `publication_task` 核对状态，不把排队当作发布成功。
