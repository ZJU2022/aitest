# Prompt：根据需求/发版说明推荐回归场景

阅读需求文档与 `skills/distilled/matrix.md`、`flows.md`，输出应执行的 **已有 Nuwa 场景名** 清单（不要生成 JSON）。

## 需求

# 需求：发版回归

产品: mysql

本次改动逻辑备份相关内容

## 要求

- 每条建议注明：场景名、为何与本次改动相关、优先级（P0/P1）
- 若语料无覆盖，明确写「需新建自动化」并说明缺什么能力


## 产品能力矩阵

# mysql 能力覆盖矩阵

| 数据库能力 | 已有场景数 | 场景名 |
|-----------|------------|--------|
| 备份/恢复 | 24 | binlog转储01-回档至原实例-拨测；binlog转储02-全部库表回档至新实例-拨测；binlog转储03-具体库表回档至新实例-拨测；mysql补充-取消备份；共享型实例-单点测试 …共24个 |
| 日志/日志包 | 5 | 共享型实例-单点测试；基础回归验证06-拨测-补充；日志场景覆盖01-拨测；日志场景覆盖02-拨测；日志场景覆盖03-拨测 |
| SSL | 3 | mysql增加ssl自动化；基础回归验证01-拨测；自动扩容 |
| 升降级/规格/磁盘 | 49 | 共享型实例-从库测试；创建升降级01-存转存-拨测；创建升降级02-存转存-8.0-拨测；创建升降级03-存转存-海外云盘-8.0-拨测；创建升降级04-存转存-海外云盘-拨测 …共49个 |
| 从库/HA | 38 | 从库实例计费验证；共享型实例-从库测试；创建升降级01-存转存-拨测；创建升降级02-存转存-8.0-拨测；创建升降级03-存转存-海外云盘-8.0-拨测 …共38个 |
| 数据库代理 | 0 | — |
| 资源回收 | 78 | binlog转储01-回档至原实例-拨测；binlog转储02-全部库表回档至新实例-拨测；binlog转储03-具体库表回档至新实例-拨测；mysql增加ssl自动化；mysql补充-取消备份 …共78个 |
| 计费项 | 37 | 从库实例计费验证；共享型实例-从库测试；创建升降级01-存转存-拨测；创建升降级02-存转存-8.0-拨测；创建升降级03-存转存-海外云盘-8.0-拨测 …共37个 |
| 参数模板 | 77 | binlog转储01-回档至原实例-拨测；binlog转储02-全部库表回档至新实例-拨测；binlog转储03-具体库表回档至新实例-拨测；lfwtest-quatity测试；mysql增加ssl自动化 …共77个 |
| 定时任务 | 1 | 临时方案-定时删除资源（uhost，mysql。mongo，pg，sqlserver） |
| 实例内 SQL 校验 | 51 | binlog转储01-回档至原实例-拨测；binlog转储02-全部库表回档至新实例-拨测；binlog转储03-具体库表回档至新实例-拨测；mysql增加ssl自动化；mysql补充-取消备份 …共51个 |
| 跨可用区 | 5 | 创建升降级05-存转存-跨可用区-拨测；创建升降级10-存转新-跨可用区-拨测；创建升降级11-存转新-HA-跨可用区-拨测；只读从库场景覆盖06-跨可用区-拨测；小版本升级07-HA-新实例-拨测-跨可用区 |
| 实例创建链路 | 84 | binlog转储01-回档至原实例-拨测；binlog转储02-全部库表回档至新实例-拨测；binlog转储03-具体库表回档至新实例-拨测；lfwtest-quatity测试；lfwtest-临时测试 …共84个 |


## Nuwa 平台规则摘要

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
