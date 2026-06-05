# MySQL 常见 Nuwa 流程（来自语料）

## A. 标准单点（基础 / 新机型）

1. 前置 1–5：VPC → 子网 → 镜像 → CreateUHostInstance → EIP（`config/nuwa-mysql-preflight-steps.json`）
2. ListUDBParamTemplate → 提取 `GroupId01`
3. CreateUDBInstance → 提取 `DBId`
4. DescribeUDBInstanceState 轮询 Running
5. DescribeUDBInstance → `VirtualIP`
6. sql×N：建库 test + users 表 CRUD（`Database` mysql / test）
7. StopUDBInstance → DeleteUDBInstance → TerminateUHostInstance

参考场景：`基础01-新机型`、`基础05 - 单点 MySQL 新机型`（output）

## B. 单点升高可用

在 A 之后增加 `UpgradeUDBInstanceToHA` 等。参考：`（单点升高可用）基础05-新机型`。

## C. 创建 + 定时升降级（存转存 / 存转新）

CreateUDBInstance → 轮询 → AddUDBScheduleTask（`ScheduleMetaData` 含 ResizeUDBInstance）→ 多轮 Get/Resize。  
参考：`创建升降级01-存转存-拨测`、`创建升降级06-存转新-单点-拨测`（data 19/20）。

## D. 只读从库

CreateUDBInstance → CreateUDBSlave → PromoteUDBSlave（部分场景）。  
参考：`只读从库场景覆盖01-拨测` …

## E. 备份 / binlog 回档

BackupUDBInstance / DescribeUDBBackup → CreateUDBInstanceByRecovery 或回档类 API。  
参考：`binlog转储01-回档至原实例-拨测`、`备份回档场景覆盖-*`。

## F. 磁盘热升级

存量或新建实例 → ResizeUDBInstance / 热升级专用步骤链。  
参考：`磁盘热升级01～有memory引擎-拨测`（data 14）。

## G. 容灾（Nuwa 侧）

模拟故障 + 检查行为；**不经过 support 转发**。  
参考：`容灾01-主节点机器挂掉` … `容灾06`（data 11）。

## H. udbproxy 综合

CreateUDBInstance → CreateUDBProxy → 路由/限流/节点增删。  
参考：`udbproxy综合测试`（data 8）。

生成时只 **组合** 上述 API 形态，禁止编造未在 chunks 出现的 Action。
