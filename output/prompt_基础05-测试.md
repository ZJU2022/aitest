# Nuwa 场景生成任务（请由大模型完成）

## 用户需求

创建单点 MySQL，CRUD

## 输出要求

- 场景名称: **基础05-测试**
- 输出文件: `output/基础05-测试.json`
- 格式: Nuwa 整包导入 JSON，含 `ScenarioList`、`VariableGroupList`、`FileList: []`
- 所有步骤 UUID 必须新生成，DependencyUUID 要一致
- 实例内检查用 **sql** 取样器（不是 mysql），变量见 skills/udb-mysql-nuwa/variables.md
- HTTP 步骤从 skills/udb-mysql-nuwa/api-catalog.md 复制骨架，禁止编造 API

## 参考场景（从 data.json 语料匹配，请阅读 corpus 或 flows 后裁剪/组合）

1. **只读从库场景覆盖07-跨可用区-拨测**（data (2).json，匹配分 28）
   - 能力: 升降级/规格/磁盘、从库/HA、资源回收、参数模板、实例内 SQL 校验、跨可用区、实例创建链路
2. **只读从库场景覆盖08-跨可用区-拨测**（data (2).json，匹配分 28）
   - 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例内 SQL 校验、跨可用区、实例创建链路
3. **基础01-新机型**（data (1).json，匹配分 28）
   - 能力: SSL、升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例内 SQL 校验、实例创建链路
4. **定时_存转存升降级**（data.json，匹配分 28）
   - 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、定时任务、实例内 SQL 校验、实例创建链路
5. **（单点升高可用）基础05-新机型**（data.json，匹配分 28）
   - 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例内 SQL 校验、实例创建链路

完整语料: `skills/distilled/corpus.json` 中搜索上述场景名。

## Agent 步骤

1. 阅读 @udb-mysql-nuwa Skill 与 `skills/udb-mysql-nuwa/api-catalog.md`
2. 以最高分参考场景为底，按用户需求**删改步骤**（不是整包无脑复制）
3. 写入 `output/基础05-测试.json`
4. 执行: `./dbassist validate output/基础05-测试.json`

## 快捷但非智能（可选）

若只需「整场景换名克隆」、不需按需求改步骤，可用规则命令:
```bash
./dbassist clone -name "基础05-测试" "创建单点 MySQL，CRUD"
```
该命令**不调用大模型**，仅关键词匹配后克隆模板。
