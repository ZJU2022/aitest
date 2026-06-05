# 发版影响分析：备份

## 建议优先回归的 Nuwa 场景

- **日志场景覆盖04-拨测**（data (2).json）
  - 能力标签: 备份/恢复、日志/日志包、资源回收、计费项、参数模板、实例创建链路
  - 相关 API: BackupUDBInstanceBinlog, BackupUDBInstanceErrorLog, BackupUDBInstanceSlowLog, CreateUDBInstance, CreateUHostInstance, DeleteUDBInstance, DeleteUDBLogPackage, DescribeEIP
- **日志场景覆盖05-拨测**（data (1).json）
  - 能力标签: 备份/恢复、日志/日志包、资源回收、计费项、参数模板、实例创建链路
  - 相关 API: BackupUDBInstanceBinlog, BackupUDBInstanceErrorLog, BackupUDBInstanceSlowLog, CreateUDBInstance, CreateUHostInstance, DeleteUDBInstance, DeleteUDBLogPackage, DescribeEIP
- **日志场景覆盖06-拨测**（data (1).json）
  - 能力标签: 备份/恢复、日志/日志包、资源回收、计费项、参数模板、实例创建链路
  - 相关 API: BackupUDBInstanceBinlog, BackupUDBInstanceErrorLog, BackupUDBInstanceSlowLog, CreateUDBInstance, CreateUHostInstance, DeleteUDBInstance, DeleteUDBLogPackage, DescribeEIP
- **（备份）基础03-新机型**（data.json）
  - 能力标签: 备份/恢复、从库/HA、资源回收、计费项、参数模板、实例内 SQL 校验、实例创建链路
  - 相关 API: BackupUDBInstance, CreateUDBInstance, CreateUHostInstance, DeleteUDBBackup, DeleteUDBInstance, DescribeEIP, DescribeImage, DescribeSubnet
- **（日志）基础04-新机型**（data.json）
  - 能力标签: 备份/恢复、日志/日志包、从库/HA、资源回收、计费项、参数模板、实例创建链路
  - 相关 API: BackupUDBInstanceBinlog, BackupUDBInstanceErrorLog, BackupUDBInstanceSlowLog, CreateUDBInstance, CreateUHostInstance, DeleteUDBInstance, DeleteUDBLogPackage, DescribeEIP

## 复制后建议增加的实例内检查

```bash
./dbassist sql crud_db
./dbassist sql version
```
将终端输出的 JSON **粘贴为 Nuwa 新步骤**（类型选 sql）。
