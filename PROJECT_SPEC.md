「社区消防设施巡检台账服务」项目文档

一、业务目标与真实使用者
本服务面向社区物业安保、工程维修与消防管理三类真实使用者：安保人员负责日常巡检录入、设施状态维护与临期处理；工程维修人员负责异常整改、整改完成上报与复检；消防管理人员负责统计总览、临期催办与审计追溯。业务目标是把纸质台账与口头交接升级为结构化、可检索、可追溯的闭环系统，降低漏检、检定过期与隐患整改不到位风险，并为消防检查提供可审计证据。系统为前后端一体部署：Go 提供 REST API 并托管前端页面，SQLite 本地持久化，固定监听 8080。

二、核心业务闭环
设施建档→按周期巡检→结论正常仅留痕；结论异常→创建整改单→整改完成上报→进入待复检→复检必须填写结论→合格则已闭环，不合格则回到待整改→继续处置直至闭环。异常巡检、整改状态流转与关键字段变更均写入追加式审计日志（操作人、原因、JSON 快照）。统计接口实时暴露待检、临期、待整改、已闭环数量，驱动管理动作。

三、实体字段与关系
1) 消防设施 Facility：ID、编号 Code（唯一）、类型 Type（灭火器/消火栓/喷淋/烟感/应急灯/其他）、位置 Location、状态 Status（正常/停用/维修中/待报废）、安装日期 InstallDate、检定到期日 InspectDueDate、最近巡检日 LastInspectDate、下次巡检日 NextInspectDate、备注 Note、创建/更新时间、软删除 DeletedAt。
2) 巡检记录 Inspection：ID、设施 ID、巡检人 Inspector、巡检日期 InspectDate、结论 Conclusion（正常/异常）、发现 Finding、创建时间。
3) 整改单 Rectification：ID、来源巡检 ID（唯一）、设施 ID、问题描述 Issue、整改限期 Deadline、责任人 Assignee、状态 Status（待整改/整改中/待复检/已闭环）、整改完成时间与说明、复检日期、复检人、复检结论 RecheckConclusion（合格/不合格，可为空但复检时必填）、创建/更新时间。
4) 操作日志 AuditLog：ID、资源类型 ResourceType、资源 ID、动作 Action、操作人 Operator、原因 Reason、JSON 快照 Snapshot、创建时间。
关系：Facility 1:N Inspection；Inspection 1:0..1 Rectification（仅异常可建）；AuditLog 以类型+ID 松散关联三类资源。

四、状态流转与约束
设施状态：正常→维修中→正常、正常→停用→正常、正常→待报废；设施仅允许软删除，删除即置 DeletedAt 且列表默认过滤。整改单状态：待整改→整改中→待复检→已闭环；复检结论不合格则回到待整改并留审计。约束：设施编号唯一；巡检日期不得晚于当天；检定到期日不得早于安装日期；仅巡检结论为异常时可创建整改单；整改限期不得早于当天；复检必须填写结论。所有校验失败返回统一业务错误。

五、API 输入输出与错误语义
统一响应：{code、message、data、request_id}。错误码：0 成功；40001 参数校验失败；40401 资源不存在；40901 唯一冲突；40902 状态冲突（正常巡检建整改单等）；42201 业务规则失败（日期/限期/复检缺结论）；50000 内部错误。HTTP 映射 200/400/404/409/422/500。
接口：GET /healthz；设施 POST/GET（分页筛选 type、location、status、inspect_due_from、inspect_due_to）/GET/{id}/PUT/DELETE；巡检 POST/GET（分页筛选 facility_id、date_from、date_to、conclusion）/GET/{id}/PUT；整改单 POST（由异常巡检创建）/GET（分页筛选 status、facility_id）/GET/{id}/PUT/{id}/rectify/{id}/recheck；审计 GET /audit-logs（分页筛选 resource_type、resource_id、action、operator、date 区间）；统计 GET /stats/overview（待检、临期、待整改、已闭环）；前端 GET / 与 /static/*。分页参数 page、page_size，返回 total 与 items。校验错误附字段级 message。

六、持久化与变更留存
SQLite 单文件，启动自动建表、外键开启、WAL 模式；表不存在或空库时写入种子数据（含 5 条缺陷 Bug 类数据：2 条异常巡检及对应整改单、1 条待复检、2 条已闭环，供前端演示与冒烟断言）。关键变更在事务内同时写业务表与审计日志：异常巡检、整改状态流转、设施编号/状态/到期日等关键字段变更，快照记录变更前后 JSON、操作人与原因。审计日志追加不修改。

七、模块边界
cmd/server：入口与依赖装配；internal/config：环境变量与默认值；internal/db：打开连接、建表、种子；internal/model：实体与字段校验；internal/store：纯 SQL 仓储，不含业务规则；internal/service：业务规则、事务编排、统计计算；internal/api：路由、处理器、统一响应与错误；internal/audit：审计写入与查询；internal/logging：slog 结构化日志。所有生产文件均被 main 装配链路、HTTP 路由或后台任务真实调用，禁止空实现、无调用模块与无意义包装。

八、关键测试
模型校验：唯一编号、巡检日期≤当天、到期日≥安装日；服务层：异常才能建整改单、限期≥当天、复检必填结论、整改不合格回退待整改、设施软删除；仓储层（内存 SQLite）：四类资源 CRUD、分页、组合筛选、唯一冲突；统计：四类数量正确；API 层（httptest）：健康检查、统一错误码、分页与筛选参数。

九、启动冒烟与验收场景
scripts/smoke_test.sh：构建二进制→以临时 SQLite 启动→trap 清理进程与临时数据→等待 8080→curl /healthz 返回 code=0→创建设施→异常巡检→创建整改单→复检闭环→断言统计变化→清理。验收场景：物业安保按类型/位置/状态/到期日筛选设施并分页；工程维修完成整改与复检闭环；消防管理查看临期/待整改统计与审计日志；前端页面完成新建设施、异常巡检、创建整改单、复检闭环全链路并看到审计留存。

十、前端可操作页面（前端配额）
前端为 Go 托管的单页应用（index.html + app.js + style.css，不计入 Go 规模），真实调用上述 API。页面包括：1) 设施台账页：筛选（类型/位置/状态/检定到期日区间）+ 分页表格 + 新建/编辑/软删除，前端校验唯一编号与日期；2) 巡检记录页：选择设施、日期、结论、发现新建巡检，异常结论高亮并可一键创建整改单；3) 整改单看板页：按待整改/整改中/待复检/已闭环分栏，执行整改完成与复检（复检必须填结论，不合格回退）；4) 统计总览页：四类卡片与按类型分布，点击跳转对应列表；5) 审计日志页：分页筛选查看操作人、原因与 JSON 快照。所有错误在页面展示统一错误码与 message。

十一、两阶段计划
初始核心版本 V1：14 个生产 Go 文件、约 1400 行非测试 Go 源码，完整可运行。文件：cmd/server/main.go、internal/config/config.go、internal/db/db.go、internal/model/model.go、internal/store/facility_store.go、inspection_store.go、rectification_store.go、audit_store.go、internal/service/facility_service.go、inspection_service.go、rectification_service.go、stats_service.go、internal/api/router.go、internal/api/handlers.go、internal/api/response.go、internal/audit/audit.go。V1 覆盖四类资源 CRUD+分页+核心筛选、审计追加、统计总览、healthz、建表种子、结构化日志、单元测试、多阶段 Dockerfile（EXPOSE 8080，linux/arm64+amd64）、smoke_test.sh、基础前端页面（设施+巡检+整改单+统计）。V1 不包含导出、提醒调度、标签管理、审计高级筛选与图表增强。
第一次业务扩写 V2：新增约 12 个生产 Go 文件、合计约 26 个生产 Go 文件、约 2800 行非测试 Go 源码（均满足 20～50 个文件、2000～5000 行）。新增真实能力：internal/store/query.go 通用组合筛选构造；internal/service/export_service.go CSV/JSON 台账导出；internal/service/reminder_service.go 临期/逾期提醒生成；internal/scheduler/scheduler.go 后台定时扫描待检与临期；internal/api/export_handlers.go 导出接口；internal/api/middleware.go 请求日志/恢复/CORS；internal/service/recheck_service.go 复检不合格升级与再分派；internal/service/tag_service.go 设施标签管理；internal/model/tag.go 标签实体；internal/audit/query.go 审计高级筛选；前端新增导出按钮、标签编辑与统计图表页。每个新文件均由路由或调度器真实调用，通过测试覆盖新增规则。

代码质量与规模约束：不得用重复代码、死代码、空实现、无调用模块或无意义包装凑行数；每个生产文件、类型和函数都必须服务于文档中的真实业务路径，并由 API、业务服务、后台任务或启动流程实际使用。
