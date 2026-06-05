# 场景: 副本集全量回归测试-Quatity

- 产品: mongo
- UUID: 2873e4a2-a331-4ab4-8f37-9500b2976b3a
- 来源: mongo/mongo/data (10).json
- 能力: 备份/恢复、日志/日志包、升降级/规格/磁盘

## API 流程

BackupUMongoDBCluster → BackupUMongoDBLog → CreateUMongoDBReplSet → DeleteUMongoDBPackageInfo → DeleteUMongoDBReplSet → DescribeUMongoDBBackupURL → DescribeUMongoDBInstance → GetUMongoDBBackupParam → GetUMongoDBLog → GetUMongoDBRecoverTimeRange → ListUMongoDBBackup → ListUMongoDBLogPackage → ModifyUMongoDBAdminPassword → ModifyUMongoDBBackupParam → RecoverUMongoDBReplSet → ResizeUMongoDBInstance → RestartUMongoDBCluster → RestoreUMongoDBReplSet → ScaleUMongoDBReplicaSet → StartUMongoDBCluster → StopUMongoDBCluster

