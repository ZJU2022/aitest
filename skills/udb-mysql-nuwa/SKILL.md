---
name: udb-mysql-nuwa
description: >-
  Generates Nuwa import JSON for UDB MySQL by reading requirement documents,
  RAG chunks from data.json, and team conventions. Use for MySQL test automation,
  dbassist build, requirement docs, Nuwa scene JSON.
---

# UDB MySQL Nuwa — Agent + RAG + Skill + Prompt

## 架构（禁止用 Go 规则克隆场景）

| 组件 | 位置 | 作用 |
|------|------|------|
| **Skill** | 本文件 + variables.md + flows.md | 规范与流程 |
| **Prompt** | prompts/generate-from-requirement.md | 生成任务模板 |
| **RAG** | skills/distilled/chunks/*.md | 从 data.json 拆出的场景与 API 片段 |
| **Agent** | Cursor 你 | 读需求 → 理解 → 新写 JSON |

Go 工具 **不**挑选最像场景复制。用户执行:

  ./dbassist build -name 场景名 requirements/xxx.md

会生成 output/场景名.agent.md（= Prompt + 需求全文 + RAG 检索结果）。**你必须阅读该文件后生成 JSON。**

## 你必须执行的步骤

1. 阅读 **需求文档**（REQUIREMENT 章节），用 bullet 写出「需求理解」。
2. 阅读 **RAG_CHUNKS**，只使用其中出现过的 API/步骤形态，**禁止编造 Action**。
3. 按理解 **新编排** 步骤顺序（可组合多个片段，不是整包复制某个场景）。
4. 输出完整 Nuwa Bundle 到任务里指定的 output/*.json。
5. 提醒用户执行: ./dbassist validate output/xxx.json

## JSON 硬约束

- 顶层: ScenarioList, VariableGroupList, FileList: []
- 实例内: Type=sql, TargetHost=${VirtualIP}, Proxy 见 variables.md
- HTTP: IsPublicGateway=true, Domain=${Url}, 断言 RetCode 与 Action
- 新 UUID; 变量 ${Passwd} 等，禁止明文密钥

## 回归 / 矩阵（同样走 Agent，不用克隆）

- 覆盖矩阵: 读 skills/distilled/matrix.md
- 回归建议: 用户执行 dbassist regress 后发你 output/regress.agent.md

## RAG 说明

chunks 目录每个 md 是一个检索单元。优先引用与需求关键词匹配的片段。
