# 场景: SQLServer综合测试

- 产品: sqlserver
- UUID: 21fa3c38-8956-41bc-9906-4e1c0cb1ccca
- 来源: sqlserver/sqlserver/data (9).json
- 能力: 备份/恢复、升降级/规格/磁盘、资源回收、实例创建链路

## API 流程

BackupUDBInstance → CreateSqlserverAccount → CreateSqlserverDatabase → CreateUDBInstance → DeleteSqlserverAccount → DeleteSqlserverDatabase → DeleteUDBInstance → DescribeSqlserverAccounts → DescribeSqlserverDatabases → DescribeSubnet → DescribeUDBBackup → DescribeUDBInstanceBackupState → DescribeUDBInstanceBackupURL → DescribeUDBInstanceState → DescribeVPC → GrantAccountPrivileges → ModifySqlserverPassword → ModifyUDBInstanceName → ModifyUDBInstancePassword → ModifyUDBInstanceRemarkName → ResizeUDBInstance → RestartUDBInstance → StartUDBInstance → StopUDBInstance → UpdateUDBInstanceBackupStrategy

