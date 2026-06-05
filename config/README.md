# Nuwa 工程约束配置

## `llm.local.json`（本机大模型，勿提交 Git）

控制台「模型设置」从此文件自动加载。复制 `llm.local.json.example` 后填写：

| 字段 | 说明 |
|------|------|
| `baseURL` | OpenAI 兼容根地址，如源启 `https://yq66.ai`（程序会拼 `/v1/chat/completions`） |
| `model` | 模型 ID，如 `gpt-5.4` |
| `apiKey` | 令牌管理里复制的密钥 |

源启教程：<https://riuwkzrplh.apifox.cn/doc-8758638>

## `nuwa-test-secrets.json`（凭据唯一来源）

| 变量 | 用途 |
|------|------|
| `Passwd` | SSH 代理云主机密码；`CreateUHostInstance` 经 `${Base64Encode(${Passwd})}` |
| `AdminPassword` | UDB 实例 root 密码；sql 取样器 `${AdminPassword}` |
| `Username` | SSH 代理登录用户 |
| `AdminUser` | MySQL 登录用户 |

修改密码时**只改本文件**，再同步 `output/**/**.json` 的 `VariableGroupList`，勿在 JSON 里写中文占位符（会导致 UHost `8314 Password Invalid`）。

## MySQL 变量组（参考 data 语料）

每个 MySQL 场景 `VariableGroupList` **至少 2 个**：

| 名称 | Description | 主要差异 |
|------|-------------|----------|
| `拨测（国内）` | 国内（不含香港/台北） | `UH_EIPType`=BGP，含完整 UHost/UDB 字段 |
| `拨测（海外）` | 海外可用区 | `UH_EIPType`=International |

CreateUDB 步骤建议 **`"MachineType": "o.mysql2m.small"` 字面量**（与语料基础回归05 一致）；仅 `${MachineType}` 在 Nuwa 未选变量组时可能为空导致 7257。

两组的 `ScenarioUUID` 均指向本场景 UUID；密码仍来自 `nuwa-test-secrets.json`。

完整模板见 `config/nuwa-mysql-variable-groups.json`（含 `ScenarioVariable`、双变量组及 `CreatedAt`/`CreatedBy` 等 Nuwa 导出字段）。

**CreateUDBInstance（默认拨测形态）**：对齐语料 `日志场景覆盖04` — `ChargeType=Month`、`Quantity=0`、`DBSubVersion=""`、`MachineType=o.mysql2m.small`，Payload **不含** `SpecificationClass`/`StorageClass`。模板见 `config/nuwa-mysql-variable-groups.json`。

O2 字段（`o2.mysql2m.small` 等）仅在目标环境 API 支持时使用；否则用经典形态。

### Nuwa 导入注意

- **新建导入**：JSON 里 `ScenarioList[0].UUID` 与两组 `ScenarioUUID` 必须一致，导入后变量组才会挂在该场景下。
- **覆盖导入**：若场景 UUID 已存在，导入时需勾选 **「覆盖变量组」**，否则步骤会更新但变量组仍为空。
- 导入后请到 **场景管理 → 变量组** 确认有 `单点5.7-国内`、`单点5.7-海外` 两条。

## `nuwa-mysql-preflight-steps.json`（MySQL 前置步骤 1–5 模板）

新建 MySQL 场景时，步骤 1–5（VPC → 子网 → 镜像 → 指定镜像 → 创建 SSH 代理云主机）的 **Payload / 提取器 / 断言** 须与本文件一致；仅步骤 `UUID` 可按场景重新生成。

`CreateUHostInstance` 关键字段（与存量成功请求一致，勿改回 Dynamic/Quantity=2/EmeraldRapids）：

- `ChargeType`: **Month**
- `Quantity`: **1**
- `MinimalCpuPlatform`: **Intel/Auto**
- `NetworkInterface.0.EIP.OperatorName`: `${UH_EIPType}`（国内 BGP / 海外 International）

## 语料与 Skills

`data/mysql/` 当前 **10** 个 JSON（`data (11)`–`data (20)`，94 场景）；增删文件后执行 `./dbassist distill`（会清空并重建 chunks）。  
归纳文档：`skills/distilled/mysql/CORPUS-GUIDE.md`；Agent 速查：`.cursor/skills/udb-mysql-nuwa/corpus-guide.md`。
