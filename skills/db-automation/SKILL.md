---
name: db-automation
description: >-
  Writes Nuwa import JSON for UCloud database products (MySQL, PostgreSQL,
  SQL Server, MongoDB, Proxy). Uses distilled Nuwa rules from 1.md and per-product
  RAG under data/. Use for dbassist build, requirement docs, Nuwa automation.
---

# 数据库 Nuwa 自动化（Agent + RAG + Skill + Prompt）

## 每次任务顺序（必须）

1. **Nuwa 平台规则**：`skills/distilled/nuwa-rules/00-PLATFORM-SUMMARY.md`
2. **MySQL 语料指南**（product=mysql）：`skills/distilled/mysql/CORPUS-GUIDE.md` + `matrix.md`
3. **需求文档**：`requirements/*.md`
4. **检索 RAG**：`skills/distilled/<product>/chunks/`
5. **新写** JSON → `./dbassist finish`

## 产品语料（当前）

| 产品 | 数据目录 | 蒸馏产物 |
|------|----------|----------|
| mysql | `data/mysql/`（**10** 文件：`data (11)`–`data (20)`，**94** 场景） | `chunks/`、`CORPUS-GUIDE.md`、`matrix.md` |
| 其他 | `data/<product>/` | 同结构 |

**注意**：`data.json`、`data (1/2/8).json` 已移除；勿再引用其 chunks。

语料增删后：

```bash
./dbassist distill
```

（会**清空** `skills/distilled/mysql/chunks/*.md` 后按现网语料重建。）

## 用户命令

```bash
./dbassist build -product mysql -name 场景名 requirements/xx.md
./dbassist finish output/mysql/xxx.json
```

## MySQL 硬约束

- `config/nuwa-test-secrets.json`、`nuwa-mysql-preflight-steps.json`、`nuwa-mysql-variable-groups.json`
- 场景 `Variable` + 双变量组；CreateUDBInstance 经典形态见 CORPUS-GUIDE / 00-PLATFORM-SUMMARY

## Cursor

`.cursor/skills/udb-mysql-nuwa/`
