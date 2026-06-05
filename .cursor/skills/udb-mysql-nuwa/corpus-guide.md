# MySQL 语料速查（Agent 必读）

完整版：`skills/distilled/mysql/CORPUS-GUIDE.md`  
矩阵：`skills/distilled/mysql/matrix.md`  
RAG：`skills/distilled/mysql/chunks/`

## 语料规模（当前）

- `data/mysql/`：**10** 个 JSON（`data (11)` … `data (20)`），**94** 场景，**562** 变量组
- 已删除：`data.json`、`data (1)`、`data (2)`、`data (8)` 等
- 蒸馏：**~200** chunks（随 `./dbassist distill` 全量重建，无过期 data.json 引用）

## 写新 JSON 时三条铁律

1. **场景 Variable + 变量组** 都要有 `MachineType`（`o.mysql2m.small` 经典形态）
2. **CreateUDBInstance**：`Month`、`Quantity=0`、`DBSubVersion=""`、无 O2 字段（参考 data 17 基础回归05）
3. **步骤 1–5** + 密码走 `config/nuwa-*.json`

## 按需求找参考场景

| 你要写… | 先搜… |
|---------|--------|
| 单点 + CRUD | `基础回归验证01-拨测`、`基础回归验证05-拨测`（data 17） |
| 升降级拨测 | `创建升降级06/07`（data 20） |
| 回档/备份 | binlog转储、备份回档场景覆盖 |
| 磁盘热升级 | 磁盘热升级01–10（data 14） |
| 容灾 | 容灾01–06（data 11） |

语料更新后：**`./dbassist distill`**
