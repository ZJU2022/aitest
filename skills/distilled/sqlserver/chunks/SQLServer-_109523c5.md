# 场景: SQLServer综合测试-新

- 产品: sqlserver
- UUID: 3216a92d-1077-4282-b6cf-4901a4bf9f28
- 来源: sqlserver/sqlserver/data (9).json
- 能力: 备份/恢复、SSL、升降级/规格/磁盘、资源回收、计费项、实例创建链路

## API 流程

BackupUDBInstance → CreateSqlserverAccount → CreateSqlserverDatabase → CreateUDBInstance → DeleteSqlserverAccount → DeleteSqlserverDatabase → DeleteUDBInstance → DescribeSqlserverAccounts → DescribeSqlserverDatabases → DescribeSubnet → DescribeUDBBackup → DescribeUDBInstanceBackupState → DescribeUDBInstanceBackupURL → DescribeUDBInstanceState → DescribeVPC → GrantAccountPrivileges → ModifySqlserverPassword → ModifyUDBInstanceName → ModifyUDBInstancePassword → ModifyUDBInstanceRemarkName → ModifyUDBInstanceSSL → ResizeUDBInstance → RestartUDBInstance → StartUDBInstance → StopUDBInstance → UpdateUDBInstanceBackupStrategy

