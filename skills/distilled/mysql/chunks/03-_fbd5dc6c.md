# 场景: 日志场景覆盖03-拨测

- 产品: mysql
- UUID: c143e9dd-6927-4544-930a-0ec577dff045
- 来源: mysql/mysql/data (15).json
- 能力: 备份/恢复、日志/日志包、资源回收、计费项、参数模板、实例创建链路

## API 流程

BackupUDBInstanceBinlog → BackupUDBInstanceErrorLog → BackupUDBInstanceSlowLog → CreateUDBInstance → CreateUHostInstance → DeleteUDBInstance → DeleteUDBLogPackage → DescribeEIP → DescribeImage → DescribeSubnet → DescribeUDBBinlogBackup → DescribeUDBInstanceState → DescribeUDBLogPackage → DescribeUHostInstance → DescribeVPC → ListUDBParamTemplate → PoweroffUHostInstance → StopUDBInstance → TerminateUHostInstance

