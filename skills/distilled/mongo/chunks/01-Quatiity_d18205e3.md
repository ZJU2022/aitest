# 场景: 分片集全量回归测试01-Quatiity

- 产品: mongo
- UUID: 60846b85-3570-4368-b648-c19762343f28
- 来源: mongo/mongo/data (10).json
- 能力: 备份/恢复、日志/日志包、升降级/规格/磁盘

## API 流程

BackupUMongoDBCluster → BackupUMongoDBLog → CreateUMongoDBShardedCluster → DeleteUMongoDBPackageInfo → DeleteUMongoDBShardedCluster → DescribeUMongoDBBackupURL → DescribeUMongoDBInstance → GetUMongoDBBackupParam → GetUMongoDBLog → GetUMongoDBShardedClusterScalePrice → ListUMongoDBBackup → ListUMongoDBLogPackage → ListUMongoDBMachineSpecByCluster → ListUMongoDBMonitorItems → ModifyUMongoDBAdminPassword → ModifyUMongoDBBackupParam → ResizeUMongoDBInstance → RestartUMongoDBCluster → RestoreUMongoDBShardedCluster → StartUMongoDBCluster → StopUMongoDBCluster

