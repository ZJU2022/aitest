---
name: db-automation
description: >-
  Writes Nuwa import JSON for UCloud database products (MySQL, PostgreSQL,
  SQL Server, MongoDB, Proxy). Uses distilled Nuwa rules from 1.md and per-product
  RAG under data/. Use for dbassist build, requirement docs, Nuwa automation.
---

# 数据库 Nuwa 自动化（Agent + RAG + Skill + Prompt）

## 每次任务顺序（必须）

1. **理解 Nuwa 平台规则**：skills/distilled/nuwa-rules/00-PLATFORM-SUMMARY.md + 检索到的规则片段
2. **理解产品需求文档**：用户 requirements/*.md
3. **检索产品 RAG**：skills/distilled/<product>/chunks/（mysql|pgsql|sqlserver|mongo|proxy）
4. **新写** 步骤 JSON（禁止整包克隆旧场景）
5. validate 后 Nuwa 导入

## 产品

当前语料: [mongo mysql pgsql proxy sqlserver]

用户执行:

  ./dbassist build -product mysql -name 场景名 requirements/xx.md

## Go 工具不调用大模型

- distill: 1.md → nuwa-rules; data/<产品> → chunks
- build: 组装 .agent.md（Prompt + Nuwa规则RAG + 产品RAG + 需求全文）
- 你（Agent）根据 .agent.md 写出 output/*.json

## 硬约束

见 nuwa-rules 摘要；产品取样器以语料和 1.md 为准。
