# 变量约定（UDB MySQL）

## 运行时注入（Nuwa 任务 / 平台）

| 变量 | 说明 |
|------|------|
| `${Url}` | 默认 `https://api.ucloud.cn` |
| `${Region}` `${Zone}` `${ProjectId}` | 拨测环境由平台注入，JSON 可留空或占位 |

## 网络 / 代理（前置 UHost）

| 变量 | 说明 |
|------|------|
| `${UhostEIP}` | SSH 代理公网 IP |
| `${Username}` `${Passwd}` | 云主机登录（值来自 `config/nuwa-test-secrets.json`） |
| `${UhostMachineType}` | 创建 UHost 用，语料值 `O` |
| `${UH_EIPType}` | `BGP`（国内）/ `International`（海外） |

## 实例（UDB）

| 变量 | 说明 |
|------|------|
| `${VirtualIP}` | sql 取样器 TargetHost |
| `${AdminUser}` `${AdminPassword}` | 实例 DBA（config 统一密码） |
| `${DBId}` | CreateUDBInstance 提取 |
| `${GroupId01}` | ListUDBParamTemplate 提取 |

## 老机型（语料场景级常见）

| 变量 | 典型值 |
|------|--------|
| `${MachineType}` | `o.mysql2m.small` |
| `${ResizeMachineType}` | `o.mysql2m.medium` |
| `${InstanceMode}` | `Normal` / `HA` |
| `${InstanceType}` | `NVMe_SSD` |
| `${SpecificationType}` | `0` 或 `1` |

## O2 新机型（变量组 + 建议写入场景 Variable）

| 变量 | 典型值 |
|------|--------|
| `${MachineType}` | `o2.mysql2m.small` |
| `${ResizeMachineType}` | `o2.mysql2m.medium` |
| `${SpecificationClass}` | `O2` |
| `${StorageClass}` | `CLOUD_RSSD` |
| `${DBSubVersion}` | `mysql-5.7.41`（随 DBTypeId 调整） |
| `${Diskspace}` | `50`（注意语料有 Diskspace / DiskSpace 两种 key） |

模板：`config/nuwa-mysql-variable-groups.json`

## SQL Proxy

```
Addr=${UhostEIP}:22
Username=${Username}
Password=${Passwd}
```

## 三层变量提醒

未选变量组调试时，**场景 `ScenarioList[].Variable` 必须带齐** `MachineType`（及 O2 的 `SpecificationClass`），否则 CreateUDBInstance 报 `7257`。
