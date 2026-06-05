# 场景: SQLServer综合测试-集群版

- 产品: sqlserver
- UUID: 92df6d7d-7c02-4a66-93dd-3bcecf4fa8a6
- 来源: sqlserver/sqlserver/data (9).json
- 能力: 备份/恢复、资源回收、计费项、实例创建链路

## API 流程

BackupUDBInstance → CreateSqlserverAccount → CreateSqlserverDatabase → CreateUDBInstance → DeleteSqlserverAccount → DeleteSqlserverDatabase → DeleteUDBInstance → DescribeSqlserverAccounts → DescribeSqlserverDatabases → DescribeSubnet → DescribeUDBBackup → DescribeUDBInstanceBackupState → DescribeUDBInstanceBackupURL → DescribeUDBInstanceState → DescribeVPC → GrantAccountPrivileges → ModifySqlserverPassword → ModifyUDBInstanceName → ModifyUDBInstanceRemarkName → RestartUDBInstance → StartUDBInstance → StopUDBInstance → UpdateUDBInstanceBackupStrategy

