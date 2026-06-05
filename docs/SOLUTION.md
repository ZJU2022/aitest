# 方案

- **1.md** → `skills/distilled/nuwa-rules/`（平台规则 RAG，每次任务强制包含摘要）
- **data/<product>/** → `skills/distilled/<product>/chunks/`
- **requirements/*.md** + **prompts/** + **@db-automation** → 理解后新写 JSON
- Go：**不**调用 LLM API，**不**克隆场景；只做 distill / RAG 检索 / validate

产品：`mysql` | `pgsql` | `sqlserver` | `mongo` | `proxy`
