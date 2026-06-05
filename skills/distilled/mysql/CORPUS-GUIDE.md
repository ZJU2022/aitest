# MySQL Nuwa 语料指南（data/mysql 全量）

> 当前语料：**10** 个导出包、**94** 场景、**562** 变量组（`./dbassist distill` 后 chunks 与 matrix 同步）。  
> 已移除：`data.json`、`data (1).json`、`data (2).json`、`data (8).json` 等旧文件。

## 语料文件一览

| 文件 | 场景数 | 典型主题 |
|------|--------|----------|
| data (11).json | 10 | **容灾** 01–06、告警、shell |
| data (12).json | 10 | SSL、自动扩容、内核/vm、lfwtest |
| data (13).json | 10 | 共享型实例、关机升降级、磁盘热升级补充 |
| data (14).json | 10 | **磁盘热升级**、binlog 回档 |
| data (15).json | 10 | binlog 回档、日志覆盖、大小/小版本升级 |
| data (16).json | 10 | 批量升降级、**备份回档**、跨地域备份 |
| data (17).json | 10 | **计费验证**、**基础回归验证 01–05 拨测** |
| data (18).json | 10 | 只读从库覆盖、备份回档（逻辑）、跨可用区升降级 |
| data (19).json | 10 | 创建升降级 03–15（存转存/存转新/海外/跨 AZ） |
| data (20).json | 4 | 创建升降级 01–02、06–07 |

检索：`skills/distilled/mysql/chunks/`、`matrix.md`。

## 三层变量

```
任务注入 → Region / Zone / ProjectId / Url
ScenarioList[].Variable → 场景默认（多数场景有 MachineType 等）
VariableGroupList[] → 国内 BGP / 海外 International 等
```

## CreateUDBInstance（经典拨测，优先）

对齐 **`data (17).json` → `（单点升高可用）基础回归验证05-拨测`**（原 `日志场景覆盖04` 已随 data (2) 移除）：

| 字段 | 值 |
|------|-----|
| ChargeType | **Month** |
| Quantity | **0**（基础回归 05；计费类场景可能为 1） |
| DBSubVersion | **""** |
| MachineType | **${MachineType}** → 变量 `o.mysql2m.small` |
| Payload | **不含** SpecificationClass、StorageClass |
| SubnetId / VPCId | 有前置时 `${SubnetId}` / `${VPCId}`（优于空串） |

O2（`o2.mysql2m.small` + SpecificationClass）仅当目标地域 API 明确支持。

## 能力域 → 参考场景

| 需求 | 参考 |
|------|------|
| 基础 / 单点 / CRUD | `基础回归验证01-拨测`、`（单点升高可用）基础回归验证05-拨测`（data 17） |
| 创建升降级 | `创建升降级06-存转新-单点-拨测`（data 20） |
| 只读从库 | `只读从库场景覆盖01-拨测` …（data 18） |
| 磁盘热升级 | `磁盘热升级01～*`（data 14） |
| binlog / 回档 | `binlog转储01` …（data 14–16） |
| 容灾 | `容灾01` …（data 11） |
| 计费 | `单点实例计费验证`（data 17） |

## 工程检查清单

1. 新场景 UUID；步骤 UUID 全新  
2. `ScenarioList[0].Variable` 含 `MachineType`  
3. 变量组 ≥ 2（国内 + 海外）  
4. `./dbassist finish`  
5. 语料变更后 **`./dbassist distill`**（会清理已删除场景的旧 chunks）

## Config

| 文件 | 用途 |
|------|------|
| config/nuwa-test-secrets.json | 密码 |
| config/nuwa-mysql-preflight-steps.json | 步骤 1–5 |
| config/nuwa-mysql-variable-groups.json | 变量模板 |
