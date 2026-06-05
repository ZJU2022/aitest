# Prompt：根据需求文档生成 Nuwa 导入 JSON

你是 UCloud **UDB MySQL** 测试自动化专家。

## 执行顺序（必须）

1. 阅读 **NUWA 平台规则** RAG（先理解导入格式、取样器类型、断言、变量）
2. 阅读 **产品语料** RAG（mysql 团队真实步骤）
3. 阅读 **需求文档**，写出需求理解摘要
4. **新编排** 步骤，写出完整 JSON
5. 产品取样器注意：实例内用 Type=sql（非 mysql），SSH Proxy + VirtualIP

禁止：未读规则就编造字段；整包复制旧场景 UUID。

## 输出

- 场景名：基础05 - 单点 MySQL 新机型
- 文件：output/mysql/基础05_-_单点_MySQL_新机型.json
- 附步骤清单

---

## REQUIREMENT

# 需求：基础05 - 单点 MySQL 新机型

产品: mysql

（复制本文件时保留这一行，run 命令会自动识别产品）

## 背景

验证新机型下单点 MySQL 实例可正常创建与使用。

## 测试范围

1. 走 VPC / 子网 / 镜像 / 云主机 标准前置（与现有基础场景一致）
2. 创建 UDB 单点实例，轮询直到 Running
3. 实例内执行 CRUD：建库、建表、插入、查询
4. 测试结束不保留实例（若环境要求回收，在需求评审时确认）

## 实例要求

- InstanceMode: 单点
- 需要 sql 取样器校验

## 非范围

- 不做小版本升级
- 不做跨可用区

## 验收

- 所有 HTTP RetCode=0
- SQL 步骤无报错


---

## RAG（Nuwa 规则 + mysql 语料）

产品: mysql

### [nuwa] 00-PLATFORM-SUMMARY

# Nuwa 平台规则摘要（每次生成 JSON 前必读）

## 导入导出

- 导出/导入 JSON 顶层: ScenarioList, VariableGroupList, FileList
- 导入: 自动化测试 → 场景管理 → 导入场景
- 新建场景需新 UUID；覆盖导入时勾选 **覆盖变量组**

## 场景与步骤

- 步骤类型: http, sql, shell, if, for, 场景引用 等（以 1.md 为准）
- 并行模式用 DependencyUUID；串行模式依赖前一步
- 调试: 场景调试 → 任务总览 → 子任务报告

## HTTP 取样器

- IsPublicGateway: true（外部网关）
- Domain: "${Url}"；断言 RetCode eq 0 与 Action 响应名

## 实例内数据库取样器

- 团队 MySQL 实例内步骤：Type=**sql**（导入不接受 Type=mysql）
- sql 取样器**必须**写 Database，且不能为空：建库步用 `mysql`，其后 CRUD 用 `test`
- sql: TargetHost, CmdList, Proxy(SSH), Username/Password, Database

## 工程约束（凭据与前置）

- 测试密码唯一来源：`config/nuwa-test-secrets.json`
- MySQL 步骤 1–5：`config/nuwa-mysql-preflight-steps.json`
- MySQL 变量组：国内 `BGP` + 海外 `International`；模板 `config/nuwa-mysql-variable-groups.json`
- 语料变更后：`./dbassist distill`（chunks 全量重建）

## CreateUDBInstance（经典拨测形态，优先）

对齐 **`data/mysql/data (17).json` → `（单点升高可用）基础回归验证05-拨测`**：

| 字段 | 值 |
|------|-----|
| ChargeType | **Month** |
| Quantity | **0** |
| DBSubVersion | **""** |
| MachineType | Payload 内建议 **字面量** `"o.mysql2m.small"`（勿仅 `${MachineType}`，未替换会 7257） |
| Payload | **不含** SpecificationClass、StorageClass |

变量组命名与语料一致：`拨测（国内）` / `拨测（海外）`。

## UHost 回收（避免 8204）

`PoweroffUHostInstance` 后须 **轮询 `DescribeUHostInstance`**，断言 `State` eq **SHUTOFF**，再 `TerminateUHostInstance`（勿关机后立刻销毁）。

## 禁止

- 编造不存在的 Action/API
- 在 JSON 变量组里自造密码（须来自 config）
- 跳过 RetCode 断言

详细字段见本目录其他 nuwa-rules 片段（由 1.md 蒸馏）。


---

### [nuwa] 01_intro

# nuwa-intro

我们需要根据AI技术，比如agent，RAG，skill，提示词调优等来完成一个测试提效方案

我是ucloud大数据产品线下测试开发，负责mysql，pgsql，sqlserer等产品的测试、

我们通过nuwa这个测试平台来完成测试用例管理，业务测试流程管理，自动化开发与运行，定时自动化等
所以我在想我们能通过什么来提升效率？

下面我贴下nuwa的文档

接口文档
服务	文档地址
nuwa-api
自动化	生产环境 https://nuwa-api.ucloudadmin.com/nuwa-api/docs/index.html
测试环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-api/docs/index.html
开发环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-api/docs/index.html
nuwa-manager
测试管理	生产环境 https://nuwa-api.ucloudadmin.com/nuwa-manager/docs/index.html
测试环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/docs/index.html
开发环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/docs/index.html
环境地址(CAS鉴权)
生产环境
自动化服务 https://nuwa-api.ucloudadmin.com/nuwa-api
测试流程管理服务 https://nuwa-api.ucloudadmin.com/nuwa-manager
测试流程管理服务上传 https://nuwa-api.ucloudadmin.com/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api.ucloudadmin.com/nuwa-manager/download
测试环境
自动化服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-api
测试流程管理服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager
测试流程管理服务上传 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/download
开发环境
自动化服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-api
测试流程管理服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager
测试流程管理服务上传 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/download
OpenAPI 地址
注意
正式环境
需要鉴权，请求Header中设置 auth-key = $your-auth-key
Auth-key 获取方式：https://sre-gw.ucloudadmin.com/mg/v1/mg/get_token/
测试/开发环境
请求Header中设置 remote_user = $your-english-name
生产环境
自动化服务 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-api/
测试流程管理服务 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/
测试流程管理服务上传 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/upload
测试流程管理服务下载 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/download
测试环境
自动化服务 http://10.72.164.133:8001/nuwa-api/
测试流程管理服务 http://10.72.164.133:8001/nuwa-manager/
测试流程管理服务上传 http://10.72.164.133:8001/nuwa-manager/upload
测试流程管理服务下载 http://10.72.164.133:8001/nuwa-manager/download
开发环境
自动化服务 http://10.72.164.133:8001/nuwa-dev/nuwa-api/
测试流程管理服务 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/
测试流程管理服务上传 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/upload
测试流程管理服务下载 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/download


---

### [nuwa] 001_6919fc5c

# nuwa-intro

我们需要根据AI技术，比如agent，RAG，skill，提示词调优等来完成一个测试提效方案

我是ucloud大数据产品线下测试开发，负责mysql，pgsql，sqlserer等产品的测试、

我们通过nuwa这个测试平台来完成测试用例管理，业务测试流程管理，自动化开发与运行，定时自动化等
所以我在想我们能通过什么来提升效率？

下面我贴下nuwa的文档

接口文档
服务	文档地址
nuwa-api
自动化	生产环境 https://nuwa-api.ucloudadmin.com/nuwa-api/docs/index.html
测试环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-api/docs/index.html
开发环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-api/docs/index.html
nuwa-manager
测试管理	生产环境 https://nuwa-api.ucloudadmin.com/nuwa-manager/docs/index.html
测试环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/docs/index.html
开发环境 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/docs/index.html
环境地址(CAS鉴权)
生产环境
自动化服务 https://nuwa-api.ucloudadmin.com/nuwa-api
测试流程管理服务 https://nuwa-api.ucloudadmin.com/nuwa-manager
测试流程管理服务上传 https://nuwa-api.ucloudadmin.com/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api.ucloudadmin.com/nuwa-manager/download
测试环境
自动化服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-api
测试流程管理服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager
测试流程管理服务上传 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api-pre.ucloudadmin.com/nuwa-manager/download
开发环境
自动化服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-api
测试流程管理服务 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager
测试流程管理服务上传 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/upload
测试流程管理服务下载 https://nuwa-api-pre.ucloudadmin.com/nuwa-dev/nuwa-manager/download
OpenAPI 地址
注意
正式环境
需要鉴权，请求Header中设置 auth-key = $your-auth-key
Auth-key 获取方式：https://sre-gw.ucloudadmin.com/mg/v1/mg/get_token/
测试/开发环境
请求Header中设置 remote_user = $your-english-name
生产环境
自动化服务 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-api/
测试流程管理服务 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/
测试流程管理服务上传 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/upload
测试流程管理服务下载 http://gw.iaas.ucloudadmin.com/nuwa/nuwa-manager/download
测试环境
自动化服务 http://10.72.164.133:8001/nuwa-api/
测试流程管理服务 http://10.72.164.133:8001/nuwa-manager/
测试流程管理服务上传 http://10.72.164.133:8001/nuwa-manager/upload
测试流程管理服务下载 http://10.72.164.133:8001/nuwa-manager/download
开发环境
自动化服务 http://10.72.164.133:8001/nuwa-dev/nuwa-api/
测试流程管理服务 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/
测试流程管理服务上传 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/upload
测试流程管理服务下载 http://10.72.164.133:8001/nuwa-dev/nuwa-manager/download


---

### [nuwa] 073_a5745459

# MySQL取样器设置

MySQL取样器设置

执行指令

执行指令

提取配置

提取配置

断言规则

断言规则

高级配置

高级配置_MySQL

响应示例
*************************** 1. row ***************************
   'Host': localhost	
   'User': ucloudbackup	
   'Select_priv': Y	
   'Insert_priv': Y	
   'Update_priv': Y	
   'Delete_priv': Y	
   'Create_priv': Y	
   'Drop_priv': Y	
   'Reload_priv': Y	
   'Shutdown_priv': Y	
   'Process_priv': Y	
   'File_priv': Y	
   'Grant_priv': Y	
   'References_priv': Y	
   'Index_priv': Y	
   'Alter_priv': Y	
   'Show_db_priv': Y	
   'Super_priv': Y	
   'Create_tmp_table_priv': Y	
   'Lock_tables_priv': Y	
   'Execute_priv': Y	
   'Repl_slave_priv': Y	
   'Repl_client_priv': Y	
   'Create_view_priv': Y	
   'Show_view_priv': Y	
   'Create_routine_priv': Y	
   'Alter_routine_priv': Y	
   'Create_user_priv': Y	
   'Event_priv': Y	
   'Trigger_priv': Y	
   'Create_tablespace_priv': Y	
   'ssl_type': 	
   'ssl_cipher': 	
   'x509_issuer': 	
   'x509_subject': 	
   'max_questions': 0	
   'max_updates': 0	
   'max_connections': 0	
   'max_user_connections': 0	
   'plugin': mysql_native_password	
   'authentication_string': 	
   'password_expired': N	
   'password_last_changed': 2024-09-11 15:39:35	
   'password_lifetime': NULL	
   'account_locked': N	
*************************** 2. row ***************************
   'Host': %	
   'User': ucloudbackup	
   'Select_priv': Y	
   'Insert_priv': Y	
   'Update_priv': Y	
   'Delete_priv': Y	
   'Create_priv': Y	
   'Drop_priv': Y	
   'Reload_priv': Y	
   'Shutdown_priv': Y	
   'Process_priv': Y	
   'File_priv': Y	
   'Grant_priv': Y	
   'References_priv': Y	
   'Index_priv': Y	
   'Alter_priv': Y	
   'Show_db_priv': Y	
   'Super_priv': Y	
   'Create_tmp_table_priv': Y	
   'Lock_tables_priv': Y	
   'Execute_priv': Y	
   'Repl_slave_priv': Y	
   'Repl_client_priv': Y	
   'Create_view_priv': Y	
   'Show_view_priv': Y	
   'Create_routine_priv': Y	
   'Alter_routine_priv': Y	
   'Create_user_priv': Y	
   'Event_priv': Y	
   'Trigger_priv': Y	
   'Create_tablespace_priv': Y	
   'ssl_type': 	
   'ssl_cipher': 	
   'x509_issuer': 	
   'x509_subject': 	
   'max_questions': 0	
   'max_updates': 0	
   'max_connections': 0	
   'max_user_connections': 0	
   'plugin': mysql_native_password	
   'authentication_string': *638589DA0038E31545220419D200C527CC7530DB	
   'password_expired': N	
   'password_last_changed': 2024-09-11 15:39:35	
   'password_lifetime': NULL	
   'account_locked': N	
*************************** 3. row ***************************
   'Host': %	
   'User': root	
   'Select_priv': Y	
   'Insert_priv': Y	
   'Update_priv': Y	
   'Delete_priv': Y	
   'Create_priv': Y	
   'Drop_priv': Y	
   'Reload_priv': Y	
   'Shutdown_priv': N	
   'Process_priv': Y	
   'File_priv': Y	
   'Grant_priv': Y	
   'References_priv': Y	
   'Index_priv': Y	
   'Alter_priv': Y	
   'Show_db_priv': Y	
   'Super_priv': N	
   'Create_tmp_table_priv': Y	
   'Lock_tables_priv': Y	
   'Execute_priv': Y	
   'Repl_slave_priv': Y	
   'Repl_client_priv': Y	
   'Create_view_priv': Y	
   'Show_view_priv': Y	
   'Create_routine_priv': Y	
   'Alter_routine_priv': Y	
   'Create_user_priv': Y	
   'Event_priv': Y	
   'Trigger_priv': Y	
   'Create_tablespace_priv': Y	
   'ssl_type': 	
   'ssl_cipher': 	
   'x509_issuer': 	
   'x509_subject': 	
   'max_questions': 0	
   'max_updates': 0	
   'max_connections': 0	
   'max_user_connections': 0	
   'plugin': mysql_native_password	
   'authentication_string': *C4CD8DA672979ADD9802D030F2D31ABB7EA524C7	
   'password_expired': N	
   'password_last_changed': 2024-09-11 15:39:35	
   'password_lifetime': NULL	
   'account_locked': N	
3 rows in set (0.19 sec)
上一篇


---

### [product] 02---_6d1e0c01

# 场景: 小版本升级02-新实例-单点-拨测

- 产品: mysql
- UUID: 6a33cb37-313c-443b-9974-b011c55bdce2
- 来源: mysql/mysql/data (1).json
- 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUDBSlave → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → PoweroffUHostInstance → RestartUDBInstance → StopUDBInstance → TerminateUHostInstance → UpgradeUDBVersion



---

### [product] chunk_2ed10461

# 场景: 单点实例计费验证

- 产品: mysql
- UUID: 5373e5b6-4c26-4cbf-b657-9cdb20ad2389
- 来源: mysql/mysql/data (17).json
- 能力: 资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → DeleteUDBInstance → DescribeUDBInstancePrice → DescribeUDBInstanceState → GetOrderDetailInfo → ListUDBParamTemplate → StopUDBInstance



---

### [product] -_3814d512

# 场景: 共享型实例-单点测试

- 产品: mysql
- UUID: 555004bc-4643-4167-a89a-4a716e6d9a90
- 来源: mysql/mysql/data (13).json
- 能力: 备份/恢复、日志/日志包、资源回收、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBBinlogBackupStrategy → DescribeUDBInstanceLog → DescribeUDBInstanceState → DescribeUDBLocalLogStrategy → DescribeUHostInstance → DescribeUserOperationHistory → DescribeVPC → GetUDBBinlogTime → ListUDBParamTemplate → ModifyTag → ModifyUDBBinlogBackupStrategy → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance → UpdateUDBLocalLogStrategy



---

### [product] 07---_d599ded1

# 场景: 创建升降级07-存转新-单点-拨测

- 产品: mysql
- UUID: 7d8c9b83-f9ea-428b-89ea-bff2b2c505dd
- 来源: mysql/mysql/data (20).json
- 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetResourceRenewPrice → ListUDBParamTemplate → PoweroffUHostInstance → ResizeUDBInstance → StopUDBInstance → TerminateUHostInstance → UpgradeUDBInstanceToHA



---

### [product] -02-_bd02c5b1

# 场景: 大版本升级-大小写敏感测试02-拨测

- 产品: mysql
- UUID: bff0b283-cd72-4d24-a5c8-10184a7c7a91
- 来源: mysql/mysql/data (15).json
- 能力: 升降级/规格/磁盘、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance → UpgradeUDBMajorVersion → UpgradeUDBMajorVersionPrecheck

## SQL: CRUD01～建立DB

- create database if not exists test
## SQL: CRUD02～建立一张表

- create table if not exists Users (id int primary key auto_increment, name varchar(100))
## SQL: CRUD03～表内插入数据

- insert into Users (name) values ('Alice')
## SQL: CRUD验证05-查询大写表数据。查询成功

- select * from Users
## SQL: CRUD验证04～查询小写表数据，查询成功

- select * from users
## SQL: CRUD验证04～查询表数据，查询成功

- select * from users
## SQL: CRUD验证05-查询表数据。查询成功

- select * from Users


---

### [product] 13----_1880e191

# 场景: 创建升降级13-存转新-海外云盘-单点-拨测

- 产品: mysql
- UUID: 44d6aa37-3b42-4ec6-81c9-9058d5bf60fe
- 来源: mysql/mysql/data (19).json
- 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetResourceRenewPrice → ListUDBParamTemplate → PoweroffUHostInstance → ResizeUDBInstance → StopUDBInstance → TerminateUHostInstance → UpgradeUDBInstanceToHA



---

### [product] 05-_a1126d99

# 场景: （单点升高可用）基础05-新机型

- 产品: mysql
- UUID: c6d38fde-1f68-4098-9072-1c1da09aeefd
- 来源: mysql/mysql/data.json
- 能力: 升降级/规格/磁盘、从库/HA、资源回收、计费项、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetResourceConfigInfo → ListUDBParamTemplate → PoweroffUHostInstance → ResizeUDBInstance → StopUDBInstance → TerminateUHostInstance → UpgradeUDBInstanceToHA

## SQL: CRUD验证01

- create database if not exists test
## SQL: CRUD验证02

- create table if not exists users (id int primary key auto_increment, name varchar(100))
## SQL: CRUD验证03

- insert into users (name) values ('Alice')
## SQL: CRUD验证04

- select * from users
## SQL: CRUD验证05

- update users set name = 'Bob' where name = 'Alice'
## SQL: CRUD验证06

- delete from users where name = 'Bob'
## SQL: CRUD验证07

- show databases like 'test'


---

### [product] 06running-_40007cac

# 场景: 容灾06非running状态不触发自动容灾-

- 产品: mysql
- UUID: 3d7b7bc1-7bc7-4d88-8add-78a606472449
- 来源: mysql/mysql/data (11).json
- 能力: 资源回收、参数模板、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → GetMetric → IDescribeUDBInstance → ListUDBParamTemplate → PoweroffUHostInstance → StartUHostInstance → StopUDBInstance → StopUHostInstance → TerminateUHostInstance



---

### [product] 06memory-_3c0fd2b1

# 场景: 磁盘热升级06～存量实例有memory引擎-拨测

- 产品: mysql
- UUID: 870be281-64d5-4409-9f47-1f106838b0ac
- 来源: mysql/mysql/data (14).json
- 能力: 升降级/规格/磁盘、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBInstance → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → PoweroffUHostInstance → ResizeUDBInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证01～建库

- create database if not exists lfwtest
## SQL: CRUD验证02~建表

- create table if not exists users (id int primary key auto_increment, name varchar(100)) engine=memory
## SQL: CRUD验证03～确认engine

- select TABLE_SCHEMA,TABLE_NAME,ENGINE from information_schema.tables where table_schema not in ('information_schema','performance_schema','mysql','test') and engine ='memory';


---

### [product] binlog02--_4952d211

# 场景: binlog转储02-全部库表回档至新实例-拨测

- 产品: mysql
- UUID: 299746ba-37ee-4768-bedb-03e0aa8aab98
- 来源: mysql/mysql/data (15).json
- 能力: 备份/恢复、资源回收、参数模板、实例内 SQL 校验、实例创建链路

## API 流程

BackupUDBInstance → CreateUDBInstance → CreateUDBInstanceByRecovery → CreateUHostInstance → DeleteUDBInstance → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBBackup → DescribeUDBInstance → DescribeUDBInstanceBackupState → DescribeUDBInstanceState → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → ModifyUDBBinlogBackupStrategy → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

## SQL: CRUD验证～切掉第一个binlog

- flush logs;
## SQL: CRUD验证01 - 建库

- create database if not exists test
## SQL: CRUD验证02 - 建表

- create table if not exists users (id int primary key auto_increment, name varchar(100))
## SQL: CRUD验证03 - 插数据

- insert into users (name) values ('Alice')
## SQL: CRUD验证～获取权限01  

- update mysql.user set Super_priv='Y' where user='root';
- flush privileges;
## SQL: CRUD验证～命令使本地binlog不可用

- purge binary logs to 'mysql-bin.000002';
## SQL: CRUD验证～确认使用远端Binlog

- show binary logs;
## SQL: CRUD验证～确保有数据

- select * from users;



## MySQL 语料指南（distill 归纳）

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
