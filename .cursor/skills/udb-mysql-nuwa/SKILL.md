---
name: udb-mysql-nuwa
description: >-
  Generates Nuwa import JSON for UDB MySQL by reading requirement documents,
  RAG chunks from data/mysql, and team conventions. Use for MySQL test automation,
  dbassist build, requirement docs, Nuwa scene JSON.
---

# UDB MySQL Nuwa — Agent + RAG + Skill + Prompt

## 架构

| 组件 | 位置 | 作用 |
|------|------|------|
| **语料指南** | `skills/distilled/mysql/CORPUS-GUIDE.md` | 10 个 JSON（11–20）、变量三层、能力域索引 |
| **流程** | `flows.md` | 单点/升降级/回档/容灾等标准链路 |
| **变量** | `variables.md` | 老机型 o.* vs O2 o2.* |
| **RAG** | `skills/distilled/mysql/chunks/` | 94 场景 + HTTP API 片段（distill 后） |
| **矩阵** | `skills/distilled/mysql/matrix.md` | 能力 → 已有场景名 |
| **Config** | `config/nuwa-*.json` | 密码、前置步骤、O2 变量模板 |

Go **不**克隆场景。用户：`./dbassist build -name … requirements/xxx.md` → 你读 `output/*.agent.md` 后 **新写** JSON。

## 你必须执行的步骤

1. 读 **CORPUS-GUIDE.md**（或 `corpus-guide.md`）+ 需求，写出需求理解。
2. 在 **matrix/chunks** 中找 1–3 个最接近的参考场景（禁止编造 Action）。
3. 新编排步骤；O2 新机型对齐 `单点5.7-海外` 变量字段。
4. 输出 Bundle：`ScenarioList` + `ScenarioList[0].Variable` + `VariableGroupList` + `FileList: []`。
5. `./dbassist finish output/mysql/xxx.json`。

## JSON 硬约束

- HTTP：`IsPublicGateway=true`，`Domain=${Url}`，断言 RetCode + Action
- 实例内：`Type=sql`，`TargetHost=${VirtualIP}`，SSH Proxy
- 新 UUID；密码来自 config
- 详见 `skills/distilled/nuwa-rules/00-PLATFORM-SUMMARY.md`

## 语料更新

`data/mysql/` 新增导出 JSON 后：

```bash
./dbassist distill
```

## 回归

`./dbassist regress` → 读 `output/regress.agent.md`，对照 `matrix.md` 列场景名。
