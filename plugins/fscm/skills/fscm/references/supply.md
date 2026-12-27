# 采购、仓库、付款和对账

先用 api_context 或 system_context 核对已连接工作空间。按任务分别查 api_workflow、api_search(access=executable) 和 api_describe。权限查询用 business_permission_check 或 api_permissions。看不到新工具时，使用当前目录已有的授权业务接口。权限被拒绝就停止该步骤，不切换身份。

## 读取和确认

- 新工具未在客户端列出时用 api_describe 查看 tool.原名。业务字段按 inputSchema 放 body。只读用 api_query。试算会创建任务，按契约用 api_call 和唯一 request_id。用户仅要求查询时不启动试算或同步。
- 写入先读[预览与提交](changes.md)。采购建档、拆单和厂家进度更新工具直接调用也只产生预览。用 api_preview 时 request_id 放外层。核对返回的 impact、原状态和截止时间，用户明确确认后以原业务参数、原 request_id、preview_id、confirmed=true 调 api_confirm。不要从脱敏值重建请求。超时先查原任务，不重复创建单据。
- 只对当前权限返回的仓库、店铺、订单和账单操作。不要把审批、登记付款、实际出款混为一项。不得向聊天返回完整账户、证件或附件签名地址。

## 库存和采购

1. 用 purchase_options 获取授权仓库，inventory_snapshot 或 purchase_analysis 按 binding_id、product 或 sku 查询。分开列出实物、可用、已分配、生产中和运输中数量及快照时间。缺失不能算零。店铺在线库存请查 online_product_get。不得用入库导入接口查库存。
2. 智能补货用 purchase_plan_preview 试算，再用 purchase_replenishment.detail.get 查询结果。用户确认建议后用 purchase_replenishment.create.post 预览创建草稿。手工采购先查重，用 purchase_order_create 建草稿，再通过 purchase_order.batch_add_items.post 添加明细。转换采购批次另查 batches 和 purchase-orders 权限。三种建单方式按需要选一种。
3. 用 purchase.purchase_orders.list 和 purchase.purchase_orders.get 核对采购单 ID、状态、数量、厂家、报价、币种与金额。草稿或修改中用 purchase_order_submit 对应的 purchase_order.submit.post 提交后自动拆单。仅历史已提交待拆状态用 purchase_order.split_by_supplier.post。回读 supplier_order_count 并用 purchase.supplier_orders.list 按 purchase_order_id 核对，禁止再次拆单。
4. 按厂家订单 ID 查 supplier_order_tracking 和 purchase.supplier_orders.get，区分已下单、已确认、唛头是否有效、生产和发货状态。明确要求才用 supplier_order_progress_update，携带当前版本和修订号。推进状态、审批及发送消息各自校验。延后收货不计入实收，结合 receiving_completion_outcome 和收货明细判断。

## 三类账单

- 付款流程用 payment_bill_tracking 或 payment_bill.request_board.get 查看进度，按申请人、执行人和币种统计。单笔用 finance.payment_bills.list、finance.payment_bills.get 和 finance.payment_bills.approval_detail 核对，查询审批轨迹不要主动同步。
- 集运费用用 consolidation_bill_summary，或 finance.payment_bills.list 传 bill_type=consolidation、consolidation_tab=pending 或 paid。未指定付款状态时分两次查询并去重，按柜号 container_number 和费用 fee_type 过滤。不能用厂家货款替代。
- 厂家账单用 supplier_bill_summary 或 finance.manufacturer_payment_bills.by_supplier_order。按柜归集厂家货款用 finance.manufacturer_payment_bills.by_consolidation_order。payment_reconciliation 查询厂家金额异常，跨单核对还需按采购单和厂家单 ID 查关联明细。不得重复合计汇总行与明细。结算可能自动建付款账单，先查原单，账单生成不等于付款成功。
