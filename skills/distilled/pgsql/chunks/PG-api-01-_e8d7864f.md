# 场景: PG综合测试-api-01-新机型

- 产品: pgsql
- UUID: 642c66f0-e85c-4b07-8d27-14a5efa02be4
- 来源: pgsql/pgsql/data (6).json
- 能力: 备份/恢复、日志/日志包、升降级/规格/磁盘、从库/HA、参数模板、实例创建链路

## API 流程

ApplyUPgSQLParamTemplate → BackupUPgSQL → BackupUPgSQLLog → CreateUPgSQLInstance → CreateUPgSQLParamTemplate → DeleteUPgSQLInstance → DeleteUPgSQLLogPackage → DescribeSubnet → DescribeVPC → DownloadUPgSQLParamTemplate → GetUPgSQLBackup → GetUPgSQLBackupStrategy → GetUPgSQLBackupURL → GetUPgSQLInstance → GetUPgSQLInstanceLog → GetUPgSQLInstanceParam → GetUPgSQLInstancePrice → GetUPgSQLMachineTypeByID → GetUPgSQLParamTemplate → GetUPgSQLRollbackTimepoint → GetUPgSQLUpgradePrice → GetUPgSQLUpgradeToHAPrice → ListUPgSQLBackup → ListUPgSQLInstance → ListUPgSQLLog → ListUPgSQLLogPackage → ListUPgSQLMachineType → ListUPgSQLMonitorItems → ListUPgSQLUser → ListUPgSQLVersion → SetUPgSQLInstanceParam → StopUPgSQLInstance → UpdateUPgSQLAttribute → UpgradeUPgSQLPrecheck

