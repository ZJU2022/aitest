# Nuwa 平台规则摘要（每次生成 JSON 前必读）

## 导入导出

- 导出/导入 JSON 顶层: ScenarioList, VariableGroupList, FileList
- 导入: 自动化测试 → 场景管理 → 导入场景
- 新建场景需新 UUID；覆盖导入时勾选 **覆盖变量组**

## 场景与步骤

- 步骤类型: http, sql, shell, if, for, 场景引用 等（以 1.md 为准）
- 并行模式用 DependencyUUID；串行模式依赖前一步
- 调试: 场景调试 → 任务总览 → 子任务报告

## HTTP 取样器

- IsPublicGateway: true（外部网关）
- Domain: "${Url}"；断言 RetCode eq 0 与 Action 响应名

## 实例内数据库取样器

- 团队 MySQL 实例内步骤：Type=**sql**（导入不接受 Type=mysql）
- sql 取样器**必须**写 Database，且不能为空：建库步用 `mysql`，其后 CRUD 用 `test`
- sql: TargetHost, CmdList, Proxy(SSH), Username/Password, Database

## 工程约束（凭据与前置）

- 测试密码唯一来源：`config/nuwa-test-secrets.json`
- MySQL 步骤 1–5：`config/nuwa-mysql-preflight-steps.json`
- MySQL 变量组：国内 `BGP` + 海外 `International`；模板 `config/nuwa-mysql-variable-groups.json`
- 语料变更后：`./dbassist distill`（chunks 全量重建）

## CreateUDBInstance（经典拨测形态，优先）

对齐 **`data/mysql/data (17).json` → `（单点升高可用）基础回归验证05-拨测`**：

| 字段 | 值 |
|------|-----|
| ChargeType | **Month** |
| Quantity | **0** |
| DBSubVersion | **""** |
| MachineType | Payload 内建议 **字面量** `"o.mysql2m.small"`（勿仅 `${MachineType}`，未替换会 7257） |
| Payload | **不含** SpecificationClass、StorageClass |

变量组命名与语料一致：`拨测（国内）` / `拨测（海外）`。

## UHost 回收（避免 8204）

`PoweroffUHostInstance` 后须 **轮询 `DescribeUHostInstance`**，断言 `State` eq **SHUTOFF**，再 `TerminateUHostInstance`（勿关机后立刻销毁）。

## 禁止

- 编造不存在的 Action/API
- 在 JSON 变量组里自造密码（须来自 config）
- 跳过 RetCode 断言

详细字段见本目录其他 nuwa-rules 片段（由 1.md 蒸馏）。
