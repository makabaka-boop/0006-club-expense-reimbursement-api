项目文档：高校社团活动经费报销审批后端服务

一、业务目标与真实使用者
本服务面向高校社团经费报销场景，目标是以纯后端 API 形态实现报销单从起草到归档的全流程线上化，保证资金不被越界使用、审批过程透明、全程可追溯。真实使用者共三类：社团成员（申请人）负责起草报销单、补录费用明细与票据、提交审批并查看进度；指导老师（审核人）负责对已提交的报销单给出通过或驳回意见；财务审核员负责对已通过的报销单进行打款登记与归档，并可查询全部变更历史。系统不要求前端页面，所有能力通过 REST API 对外提供，固定监听 8080 端口。

二、核心业务闭环
闭环为：成员创建草稿报销单并录入费用明细与票据凭证 → 提交审批时进行预算与资格校验 → 指导老师审核通过或驳回 → 驳回后成员修改并重新提交 → 通过后财务登记打款 → 打款完成后归档 → 归档单只读留存。全程每次状态变更均写入变更历史，形成可审计的完整证据链。任何一步失败都返回明确错误且不产生半成品数据。

三、实体字段与关系
实体共六类，均以 MySQL 表落库。
Club（社团）：id、name、total_budget、remaining_budget、created_at、updated_at。
Member（成员）：id、club_id、name、student_no、role（member/advisor/finance）、created_at。
Reimbursement（报销单）：id、reimbursement_no、club_id、applicant_id、activity_name、activity_date、status、total_amount、receipt_url、remark、version、created_at、updated_at。
ExpenseItem（费用明细）：id、reimbursement_id、category、amount、description、occurred_date。
ApprovalRecord（审批记录）：id、reimbursement_id、reviewer_id、action（approve/reject）、comment、created_at。
StatusHistory（状态历史）：id、reimbursement_id、from_status、to_status、operator_id、reason、created_at。
关系：Club 一对多 Member 与 Reimbursement；Member 作为申请人一对多 Reimbursement；Reimbursement 一对多 ExpenseItem、ApprovalRecord、StatusHistory。报销单总金额必须与明细金额合计一致。

四、状态流转与约束
状态枚举：draft 草稿、submitted 已提交、approved 已通过、rejected 已驳回、paid 已打款、archived 已归档。
合法流转：draft→submitted；submitted→approved；submitted→rejected；rejected→draft（修改后重新提交）；approved→paid；paid→archived。其余流转一律拒绝并返回 409。
核心约束：报销金额必须为正且不超过社团剩余预算；费用类别与活动日期必填；票据凭证必填；申请人必须属于该社团；仅草稿可编辑或删除明细，提交后明细锁定；同一报销单在非终态中只允许一次有效提交，重复提交返回冲突；审核仅限 submitted，打款仅限 approved，归档仅限 paid；每次状态变更必须在同一事务内写入 StatusHistory；通过审核时需校验并扣减剩余预算，扣减采用带版本条件的原子更新，避免并发越界。

五、API 输入输出与错误语义
所有业务接口前缀 /api/v1，采用 JSON 请求与响应。统一成功体为 {code:0, message:ok, data:...}；统一错误体为 {code:业务码, message:错误描述, data:null}，HTTP 状态码与业务码并存。
接口清单：
POST /api/v1/reimbursements 创建草稿，输入 club_id、applicant_id、activity_name、activity_date、receipt_url、remark、items[]，返回报销单与明细。
POST /api/v1/reimbursements/{id}/submit 提交审批，无额外业务输入，触发预算与资格校验。
GET /api/v1/reimbursements 列表检索，query 含 page、page_size、status、club_id、applicant_id、activity_name 模糊、date_from、date_to。
GET /api/v1/reimbursements/{id} 详情，返回报销单、明细、审批记录、状态历史。
POST /api/v1/reimbursements/{id}/approve 审核通过，输入 reviewer_id、comment。
POST /api/v1/reimbursements/{id}/reject 审核驳回，输入 reviewer_id、comment。
POST /api/v1/reimbursements/{id}/pay 打款登记，输入 finance_id、paid_at、channel。
POST /api/v1/reimbursements/{id}/archive 归档，输入 operator_id。
GET /api/v1/reimbursements/{id}/history 变更历史，分页返回 StatusHistory。
GET /healthz 健康检查，返回 200 与 ok。
错误语义：400 表示参数缺失或格式错误；403 表示操作人无权限或非该社团成员；404 表示资源不存在；409 表示状态冲突或重复提交；422 表示预算越界、金额非正等业务校验失败；500 表示数据库或内部异常。金额、日期等格式校验失败返回 400，预算不足返回 422，重复提交与非法流转返回 409。

六、持久化与变更留存
使用 MySQL，通过 migrations 目录维护建表与演进脚本。报销单、明细、审批记录、状态历史均持久化；审批记录与状态历史只增不改，禁止更新或删除，确保可追溯。创建报销单及其明细、状态流转与其历史日志分别在事务内原子提交；报销单表使用 version 字段做乐观锁，更新按版本条件匹配，失败即返回 409，避免并发审核/打款覆盖。数据库连接串、迁移开关由环境变量或配置文件注入。

七、模块边界
采用分层结构并严格单向依赖：cmd/server 负责启动与装配；internal/httpapi 负责路由、handler、middleware（日志、恢复、错误归一）；internal/service 承载业务规则、状态机与事务编排；internal/repository 只做数据访问与 SQL；internal/model 定义实体与状态常量；internal/validator 做入参校验；internal/errcode 定义错误码；internal/migration 提供迁移。handler 不写业务逻辑，service 不接触 HTTP，repository 不感知状态机。每个模块都必须被 API、业务服务、后台任务或启动路径真实调用，禁止无调用模块。

八、关键测试
必测用例：全量合法状态流转与每条非法流转被拒；金额为零或负数被拒、超过剩余预算被拦截；同一单重复提交返回冲突；提交、审核、打款、归档每次变更都生成对应 StatusHistory 且内容正确；票据缺失、活动日期缺失、非社团成员申请被拒；乐观锁并发提交只允许一个成功；健康检查返回 200。

九、启动冒烟与验收场景
scripts/smoke_test.sh 必须真实编译并启动服务、请求 /healthz 断言 200、再走创建→提交→通过→打款→归档全链路并断言各步成功，最后用 trap 清理进程与临时数据（含数据库测试数据）。验收场景：健康检查返回 200；全链路闭环成功；预算越界被 422 拦截；重复提交返回 409；变更历史完整可查；Dockerfile 同时支持 linux/arm64 与 linux/amd64 构建并 EXPOSE 8080；docker-compose.yml 可拉起 MySQL 与服务。开发过程需沉淀 5 条 Bug 数据，每条含复现步骤、根因与修复验证，作为质量闭环证据。

十、分阶段计划
初始核心版本：实现上述全部闭环与 9 个核心 API、六类实体、状态机、事务与历史日志、健康检查、Dockerfile、docker-compose.yml、smoke_test.sh。代码规模约 1600~2200 行非测试 Go 有效代码、18~24 个生产 .go 文件，完整可运行，不额外凑代码。文件示例：cmd/server/main.go；internal/config/config.go；internal/model/club.go、member.go、reimbursement.go、expense_item.go、approval_record.go、status_history.go；internal/errcode/errcode.go；internal/validator/validator.go；internal/repository 下报销单、明细、审批、历史、预算相关仓储；internal/service 下报销、审核、打款、归档、历史相关服务；internal/httpapi 下 router、各 handler、middleware；internal/migration 迁移文件。
第一次业务扩写：在初始版本之上新增真实业务能力，使规模达到约 2600~3800 行非测试 Go 有效代码、28~40 个生产 .go 文件，最终满足验收规模。扩写内容包括：社团与成员管理（建社、预算充值/冻结、成员入社/离社）、多级审批与批量审批（指导老师初审、财务复审）、费用类别字典与按类别限额校验、月度与社团支出报表及统计导出、归档单只读检索增强（金额与日期范围、模糊搜索）、幂等键与审计事件。以上能力均通过新增 API、业务服务与仓储被真实调用，禁止以复制粘贴、空实现、无调用模块或纯注释凑规模。

十一、规模与质量约束
本项目非测试 Go 源码严格大于 2000 且小于 5000 行，非测试 .go 文件严格大于 20 且小于 50 个；测试代码、前端页面及 HTML/JS/CSS 等资源、vendor、空行与纯注释均不计入。保持 API 服务形态，不新增前端页面。所有生产代码必须被 API、业务服务、后台任务或启动路径真实调用，禁止死代码、无意义包装与复制粘贴。

代码质量与规模约束：不得用重复代码、死代码、空实现、无调用模块或无意义包装凑行数；每个生产文件、类型和函数都必须服务于文档中的真实业务路径，并由 API、业务服务、后台任务或启动流程实际使用。

本阶段最终提醒：只实现初始核心版本并按上面的初始规模分多轮、小批量写文件；不要尝试在单次响应中输出整个项目，最终交付规模留到第一次业务扩写。
